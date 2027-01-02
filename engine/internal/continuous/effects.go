// Package continuous keeps the continuous effects that resolving spells and abilities create (611.2) and their shields (615.7), and the copy effects of permanents that enter as a copy for a duration (707.5):
// it creates them, ends them, and says what the rules in force about a player come to (613.10, 613.11).
// It reads the game through the interfaces it declares, which the state the mechanics share satisfies, and asks upward through [Asks].
package continuous

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// existing is which IDs are those of an object that still exists (400.7).
type existing interface {
	Exists(id model.ObjectID) bool
}

// changes is how the layers are told that what they read changed.
type changes interface {
	LayersChanged()
}

// batching is how what happens at once is bracketed (603.2).
type batching interface {
	Begin()
	End(g eventbatch.Closing)
}

// tables is what reading the characteristics of the battlefield asks.
type tables interface {
	BattlefieldLayers() []layers.Row // read only
}

// ending is what ending effects reads, and writes.
type ending interface {
	existing
	changes
	batching
	tables
}

// ScopeMatcher is the game as a source sees it, which says which objects a filter of its matches.
type ScopeMatcher interface {
	Matches(f *model.ObjectFilter, id model.ObjectID) bool
}

// scopes is what determining the objects of an effect that begins reads (611.2c).
type scopes interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	Exists(id model.ObjectID) bool
	IDs() model.ObjectID // every ID an object has had is below it
	Zone(id model.ObjectID) model.Zone
}

// starting is what beginning an effect reads, and writes.
type starting interface {
	scopes
	Tick() cardtext.Timestamp
	NoteGrant(id model.ObjectID, parts *cardtext.Parts)
	changes
	batching
}

// creation is what creating an effect reads, and writes.
type creation interface {
	starting
	TurnNumber() int
	tables
}

// batchClosing is what a batch of events closing reads of the game for the effects, and writes.
type batchClosing interface {
	ending
	starting
}

// commandZones is what reading the cards in the players' command zones asks.
type commandZones interface {
	Count() model.PlayerID
	CommandZone(p model.PlayerID) []model.ObjectID
}

// rulesInForce is what reading the rules in force asks of the game ([rules.InForce]).
type rulesInForce interface {
	StoredCount() int
	StoredEffect(i int) (rules.Effect, bool)
	Battlefield() []model.ObjectID
	Emblems() []model.ObjectID
	commandZones
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
	Timestamp(id model.ObjectID) cardtext.Timestamp
	View(source model.ObjectID, you model.PlayerID) model.View
}

// Asks is what the effects ask upward: the cards for their views, the casting rules whether a rule can be applied, the resolution in progress, and the closing of a batch.
type Asks interface {
	eventbatch.Closing
	Resolving() bool                                             // a spell or ability is resolving (611.2b)
	CanApply(source model.ObjectID, r model.ScopedRulesMod) bool // whether a rule about casting can be applied (601.3)
	Matcher(source model.ObjectID, you model.PlayerID) ScopeMatcher
	// ViewTracking returns the game as the source sees it for the player, the objects read from the table, as a "for as long as" condition reads it:
	// it loses track of a permanent as it phases out (702.26f, 611.2b).
	ViewTracking(source model.ObjectID, you model.PlayerID, table []layers.Row) model.View
}

// Effects are the continuous effects of a game.
type Effects struct {
	// effects lists the continuous effects created by resolving spells and abilities (611.2), and by entering as a copy for a duration, that haven't ended, in the order they were created: their timestamp order (613.7b).
	effects []effect
	// unstarted lists the effects of the resolution in progress whose duration hasn't started (611.2b), in the order they were created.
	unstarted []unstarted
	// effectsMade counts the continuous effects created, for their ids.
	effectsMade int
}

// unstarted is an effect "for as long as" a condition that didn't hold as it was created: all of it but what is determined as it begins, its objects (611.2c),
// which scope says, and its id.
type unstarted struct {
	effect effect
	scope  model.Scope
}

// lines is how the fingerprint of the game starts the parts it is made of.
type lines interface {
	Line(part string)
	LineOf(part string, index int)
}

// writer is how the effects are written in the fingerprint of the game.
type writer interface {
	Num(n int)
	Flag(v bool)
	lines
	SeenBy(source model.ObjectID, you model.PlayerID) // whose view the numbers of what follows are worked out in
	ObjectIDs(ids []model.ObjectID)
	Scope(s model.Scope)
	Parts(p *cardtext.Parts)
	Rules(rs []model.ScopedRulesMod)
	ScopedReplacements(rs []model.ScopedReplacement)
}

// CopyInto returns a copy of the effects, in what the other holds already when it is large enough.
// The slices of an effect are shared, as nothing changes them once it is created: only what is left of its shield, a value, changes.
func (ce *Effects) CopyInto(into Effects) Effects {
	c := *ce
	into.effects = append(into.effects[:0], ce.effects...)
	c.effects = into.effects
	into.unstarted = append(into.unstarted[:0], ce.unstarted...)
	c.unstarted = into.unstarted
	return c
}

// FingerprintMade writes how many effects have been created. The mechanic is written in two places of the fingerprint: this, and the effects.
func (ce *Effects) FingerprintMade(w writer) { w.Num(ce.effectsMade) }

// Fingerprint writes the effects.
func (ce *Effects) Fingerprint(w writer) {
	for i := range ce.effects {
		w.LineOf("effects", i)
		ce.effects[i].fingerprint(w)
	}
	for i := range ce.unstarted {
		w.LineOf("unstarted", i)
		ce.unstarted[i].effect.fingerprint(w)
		w.Scope(ce.unstarted[i].scope)
	}
}

// Create is where a resolution's continuous effect is made (611.2): the effect that source, as the spell or ability of player you resolves, has for
// the continuous effect c, lasting as long as until says. It begins at once ([Effects.begin]), unless its condition, "for as long as", doesn't hold: it then waits for it to,
// while the resolution goes on, and does nothing otherwise (611.2b).
//   - the objects of c.Objects that its modifications affect are determined as it begins, and are the same afterwards (611.2c): the permanents, the spells and the cards in exile of a [model.TheseObjects] that are still there,
//     or the objects that match a [model.Matching]. c.Objects is one whenever there are modifications. A rules modification keeps its own scope, which it is read against
//     when the rule applies, and which is every object if it has none; a [model.DamageCantBePrevented] with one is a mistake in the card, which panics, as the engine reads it of all damage;
//   - its values are fixed (611.2d), so one that is [model.Dynamic] is a mistake in the card, which panics;
//   - a replacement effect of it watches the events its [model.ScopedReplacement] says it is about, whatever the type of event ([model.Proposed]).
//     An effect that is none, and one whose This is set, which belongs to a static ability, are mistakes in the card, which panic;
//   - the Shield of its prevention effect ([model.PreventTheNext]) is what is left of its shield from then on, which the effect alone keeps, and the effect lasts until it is
//     used up too (615.3, 615.7). A shield is the whole of its effect, so that nothing else ends with it: a shield beside a modification, a rule or another replacement
//     effect, and a negative one, are mistakes in the card, which panic. A card needing a shield and something else creates each as its own effect;
//   - a [model.Duration] with Next is for an effect that has cost effects, [model.AsThoughFlash], or [model.DoesntUntap] about [model.TheseObjects], and nothing else, as only casting a spell and an untap step end such an effect
//     before its point does ([Effects.EndAt], momentUsedUp): any other is a mistake in the card too. A shield is next by create, not by its Duration.
//
// A static ability it grants that applies in a layer has its effect generated as the ability is gained (the layers' applyLayer), from then on (613.1f, 604.2).
func (ce *Effects) Create(w creation, g Asks, source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	if until.Next && !canBeUsedUp(c) {
		panic("a resolution's effect for its next occurrence only has Mods or Replacements, or no rules, or rules the engine doesn't use up: only cost effects, AsThoughFlash, and DoesntUntap of TheseObjects, are") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	if len(c.Mods) > 0 && c.Objects == nil {
		panic("a resolution's modification has no objects to modify: say them in the Objects of the effect (611.2c)") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	p := cardtext.CompileMods(c.Mods)
	if p.Reads != 0 {
		panic("a resolution's modification has a Dynamic value: evaluate it at resolution and pass it as Fixed (608.2h, 611.2d)") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	// A rule about casting that can't be applied is left out, and the rest created, as the casting rules tell it; the other broken data of a resolution's effect panics, until #114 has the catalog check it.
	applied := make([]model.ScopedRulesMod, 0, len(c.Rules))
	for _, r := range c.Rules {
		if _, unpreventable := r.Mod.(model.DamageCantBePrevented); unpreventable && r.Scope != nil {
			panic("a rule that the damage of some sources can't be prevented, which the engine reads of all damage only") //nolint:forbidigo // 615.12, 609.7c: a card that makes this mistake is a bug in the card, found the first time it resolves
		}
		if !g.CanApply(source, r) {
			continue
		}
		if these, ok := r.Scope.(model.TheseObjects); ok {
			r.Scope = slices.Clone(these) // the card's slice isn't ours to share
		}
		applied = append(applied, r)
	}
	replacements := make([]model.ScopedReplacement, len(c.Replacements))
	var shield int
	for i, r := range c.Replacements {
		switch {
		case r.Effect == nil:
			panic("a resolution's replacement effect that is none") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
		case r.Effect.WatchesItself():
			panic("a resolution's replacement with This, a static ability's own object: a resolution names its objects in Affected") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
		case r.Shield < 0 || r.Shield != 0 && (len(c.Replacements) > 1 || len(c.Mods) > 0 || len(c.Rules) > 0):
			panic("a resolution's shield that is negative or not the whole of its effect: a shield is an effect of its own, with its own amount (615.7), which ends once used up (615.3), as PreventTheNext builds it") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
		}
		r.Affected = slices.Clone(r.Affected) // the card's slice isn't ours to share
		r.Players = slices.Clone(r.Players)
		shield, r.Shield = r.Shield, 0
		replacements[i] = r
	}
	e := effect{
		Source: source, You: you, Parts: p, rules: applied, replacements: replacements, shield: shield, until: durationOf(you, w.TurnNumber(), until),
	}
	e.until.next = e.until.next || shield > 0
	scope := c.Objects
	if these, ok := scope.(model.TheseObjects); ok {
		scope = slices.Clone(these) // the card's slice isn't ours to share
	}
	ce.start(w, g, e, scope)
}

// Carry has the effects that modify the permanent spell from modify the permanent to it became (400.7a, 400.7b). It is for the batch of the move, before the effects
// with no object left are dropped. The zone changes call it.
func (ce *Effects) Carry(w changes, from, to model.ObjectID) {
	for i := range ce.effects {
		if at := slices.Index(ce.effects[i].Objects, from); at >= 0 {
			ce.effects[i].Objects = slices.Clone(ce.effects[i].Objects) // a clone of the game shares it
			ce.effects[i].Objects[at] = to
			w.LayersChanged()
		}
	}
}

// Copy creates the copy effect that has the permanents become copies with the values, until the point, a resolution's (707.4) or that of a permanent entering as a copy for a duration (707.5, 611.2a, 613.2a): the values are fixed as it is created (707.2b, 611.2d).
func (ce *Effects) Copy(w creation, g Asks, source model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face, permanents ...model.ObjectID) {
	e := effect{Source: source, You: you, Parts: cardtext.NewParts(cardtext.CopyOf{Values: values}), until: durationOf(you, w.TurnNumber(), until)}
	ce.start(w, g, e, model.TheseObjects(permanents))
}

// start begins the effect, unless its duration has already ended: one "for as long as" something that isn't so as it is created begins later, if its creation was in a resolution (611.2b, 608.2c).
func (ce *Effects) start(w creation, g Asks, e effect, scope model.Scope) {
	if e.until.asLongAs != nil && !e.holds(g, w.BattlefieldLayers()) {
		if g.Resolving() {
			e.Timestamp = w.Tick() // as it is created, not as it begins (613.7b)
			ce.unstarted = append(ce.unstarted, unstarted{effect: e, scope: scope})
		}
		return
	}
	ce.begin(w, g, e, scope)
}

// begin begins the effect, whose modifications are about the objects the scope says as it does (611.2c). It makes nothing if nothing is left of the effect ([Effects.noneLeft]).
func (ce *Effects) begin(w starting, g Asks, e effect, scope model.Scope) {
	if len(e.Parts.Mods) > 0 {
		e.Objects = ce.affectedAtStart(w, g, e.Source, e.You, scope)
		for _, id := range e.Objects {
			if w.Zone(id) == model.ZoneExile {
				w.NoteGrant(id, &e.Parts)
			}
		}
	}
	if len(e.Objects) == 0 {
		e.Parts = cardtext.Parts{}
	}
	if ce.noneLeft(w, &e) {
		return
	}
	ce.effectsMade++
	e.ID = cardtext.EffectID(ce.effectsMade)
	if e.Timestamp == 0 { // one that waited has it from its creation
		e.Timestamp = w.Tick()
	}
	w.Begin()
	defer w.End(g)
	// One that waited is before those created since (613.7b).
	at, _ := slices.BinarySearchFunc(ce.effects, e.Timestamp, func(o effect, t cardtext.Timestamp) int { return cmp.Compare(o.Timestamp, t) })
	ce.effects = slices.Insert(ce.effects, at, e)
	w.LayersChanged()
}

// affectedAtStart returns the objects that a scope says an effect that modifies the characteristics or control of objects affects as it begins (611.2c).
func (*Effects) affectedAtStart(w scopes, g Asks, source model.ObjectID, you model.PlayerID, scope model.Scope) []model.ObjectID {
	switch s := scope.(type) {
	case model.TheseObjects:
		var affected []model.ObjectID
		for _, id := range s {
			if w.IsPermanent(id) || w.Exists(id) && (w.Zone(id) == model.ZoneStack || w.Zone(id) == model.ZoneExile) {
				affected = append(affected, id)
			}
		}
		return affected
	case model.Matching:
		v := g.Matcher(source, you)
		zones := cardtext.ZonesOf(s)
		var matching []model.ObjectID
		for id := model.ObjectID(1); id < w.IDs(); id++ {
			if w.Exists(id) && zones.Has(w.Zone(id)) && v.Matches(&s.Filter, id) {
				matching = append(matching, id)
			}
		}
		return matching
	}
	return nil
}

// Index returns the index in [Effects].effects of the effect that has the id, and false if there is none: it has ended.
func (ce *Effects) Index(id cardtext.EffectID) (int, bool) {
	k := slices.IndexFunc(ce.effects, func(e effect) bool { return e.ID == id })
	return k, k >= 0
}

// ShieldLeft returns what is left of the shield of the effect that has the id (615.7), 0 if it is no shield or has ended.
func (ce *Effects) ShieldLeft(id cardtext.EffectID) int {
	if k, ok := ce.Index(id); ok {
		return ce.effects[k].shield
	}
	return 0
}

// Count returns how many effects are stored, and layered the part the layers apply of the one at the index, in the order they were created (613.7b).
func (ce *Effects) Count() int                   { return len(ce.effects) }
func (ce *Effects) Layered(i int) *layers.Effect { return &ce.effects[i].Effect }

// RulesEffect returns what the effect at the index changes of the rules of the game, and whether it changes anything of them.
func (ce *Effects) RulesEffect(i int) (rules.Effect, bool) {
	e := &ce.effects[i]
	if len(e.rules) == 0 {
		return rules.Effect{}, false
	}
	return rules.Effect{Ref: rules.Ref{Origin: rules.OriginEffect, Source: e.Source, Effect: e.ID}, You: e.You, Stamp: layers.EffectStamp(e.Timestamp), Mods: e.rules}, true
}

// AppendReplacements appends to dst the replacement and prevention effects of the effects (614.1, 615.1), in the order of the effects, each with whose events it watches.
func (ce *Effects) AppendReplacements(dst []replacement.Scoped) []replacement.Scoped {
	for i := range ce.effects {
		e := &ce.effects[i]
		for _, r := range e.replacements {
			dst = append(dst, replacement.Scoped{Affected: r.Affected, Players: r.Players, InForce: replacement.InForce{Effect: r.Effect, Source: e.Source, You: e.You, From: e.ID}})
		}
	}
	return dst
}

// BatchCloses is what a batch of events closing does to the effects: those that end then ([Effects.EndAt]), then those waiting for a condition that now holds begin (611.2b).
func (ce *Effects) BatchCloses(w batchClosing, g Asks) {
	ce.EndAt(w, g, AsBatchCloses())
	ce.unstarted, _ = compact(ce.unstarted, func(u *unstarted) bool {
		if !u.effect.holds(g, w.BattlefieldLayers()) {
			return false
		}
		ce.begin(w, g, u.effect, u.scope)
		return true
	})
}

// DropUnstarted drops the effects whose duration didn't start during the resolution that created them, which do nothing (611.2b).
func (ce *Effects) DropUnstarted() {
	clear(ce.unstarted)
	ce.unstarted = ce.unstarted[:0]
}

// EndAt ends the continuous effects created by resolutions (611.2) that end at the moment, and is the only place they end.
// An effect ends by its duration ([duration.at]), by a condition that no longer holds as a batch closes (611.2b, momentBatchCloses),
// by being used up (an effect for the next occurrence only ends once the code that applied it says so, momentUsedUp, which an occurrence that doesn't apply it never does,
// and a shield once the damage it has prevented leaves nothing of it, 615.7;
// one used for some of its objects alone ends for those, and goes on for the others, [effect.restOf]),
// and by its player leaving the game if it gives them control of objects (800.4a, momentLeftGame): what it gave goes back at once.
// A duration until a player's turn lasts, once they have left the game, until that turn would have begun (800.4m, 800.4k).
// It removes an effect whole and never changes one: what is left of an effect used up for some of its objects is a new effect, which takes its place.
// Every effect it ends starts a new generation, like every effect created ([layers.Layers.Changed]).
// It brackets itself and tells the layers only when something ended: no caller needs to know about batches, and one inside a batch (a batch closing, leave's bracket,
// the cleanup step's) makes the bracket join that batch.
// The effects apply in timestamp order whatever their condition (613.7): an effect whose condition doesn't hold any longer is ended here before the layers are read again.
//
// As a batch closes it first drops the effects that can no longer apply to anything, which no rule ends, as one about objects that have ceased to exist applies to nothing (400.7, 111.7):
// every object of the effect has ceased to exist, and every rule and replacement effect it has is about objects that have ([Effects.noneLeft]).
// The layers are told of what it dropped right after, and before a condition reads the table, so that the condition reads the table of the new generation and not a stale one.
// It runs before anything else that settles the game reads the table of the battlefield ([layers.Layers.BattlefieldLayers]): a creature that dies under an effect that lasts until end of turn
// would otherwise cost a second table, once the effect is dropped.
//   - An effect that has a rule with no scope, or a [model.Matching] one, or a replacement effect with no Affected, is never dropped: it may apply to objects that don't exist yet.
//     That can't leave what [layers.Layers.Summary] deduces from the parts of effects (layers, control, granted triggers) stuck: a part's objects are always determined as the effect begins,
//     a Matching included (611.2c), so only an effect that combines modifications with such a rule or replacement and lasts until the end of the game could. No catalog card does.
//   - It drops an effect whole, never a part of one: a part whose objects have all ceased to exist applies to nothing, so it may stay with the parts that still apply (611.2c).
//     Only being used up ends a part by itself, and what is left of the effect is then a new effect with an id of its own, whose rules may have other places among its rules:
//     a [rules.Ref], which names a rule by its effect and its place (a permission cast through, and the number of spells cast through it), never names one of the new effect's by an old ref.
//   - An object a resolution modifies has its last known information taken as it leaves its zone, whichever it is (the zone changes'), so dropping an effect once all its objects
//     are gone changes none of them after the fact (608.2h).
//   - 400.7h: the permission to cast a card is about the card, and still applies once the cast has moved it to the stack, until it is paid for (601.2h):
//     no batch may close between the two, or this drops the permission before the cost is paid.
//   - 400.7a, 400.7b: an effect on a permanent spell continues on the permanent it becomes, which [Effects.Carry] moves it to in the batch of the move, or this drops it.
func (ce *Effects) EndAt(w ending, g Asks, m Moment) {
	if len(ce.effects) == 0 {
		return
	}
	w.Begin()
	defer w.End(g)
	if m.kind == momentUsedUp && m.objects != nil && ce.useUpFor(w, m.effect, m.objects) {
		return
	}
	if m.kind == momentBatchCloses {
		var dropped bool
		ce.effects, dropped = compact(ce.effects, func(e *effect) bool { return ce.noneLeft(w, e) })
		if dropped {
			w.LayersChanged()
		}
	}
	var table []layers.Row // taken the first time an effect has a condition to read it by, as the battlefield is after the change that made it false
	var ended bool
	ce.effects, ended = compact(ce.effects, func(e *effect) bool {
		switch {
		case e.until.at(m):
			return true
		case m.kind == momentUsedUp:
			return e.ID == m.effect && e.until.next // 611.2f, 502.3, 615.3: an effect for the next occurrence, or a shield, only ends once used up
		case m.kind == momentLeftGame:
			to, gives := e.Parts.Gainer(e.You)
			return gives && to == m.player // 800.4a
		case m.kind == momentBatchCloses && e.until.asLongAs != nil:
			if table == nil {
				table = w.BattlefieldLayers()
			}
			return !e.holds(g, table) // an effect doesn't begin again once it has ended, even if its condition holds again later
		}
		return false
	})
	if ended {
		w.LayersChanged()
	}
}

// useUpFor ends the effect for the next occurrence only that has the id, for the objects an occurrence used it for, and reports whether something is left of it:
// it then puts what is left of it ([effect.restOf]) in its place, as a new effect with an id of its own, and the layers are told. It reports false, and changes nothing, if nothing is left, which [Effects.EndAt] then ends whole.
func (ce *Effects) useUpFor(w changes, id cardtext.EffectID, used []model.ObjectID) bool {
	for i := range ce.effects {
		if e := &ce.effects[i]; e.ID == id && e.until.next {
			rest, ok := e.restOf(used)
			if ok {
				ce.effectsMade++
				rest.ID = cardtext.EffectID(ce.effectsMade)
				ce.effects[i] = rest
				w.LayersChanged()
			}
			return ok
		}
	}
	return false
}

// noneLeft reports whether nothing is left of the effect: every object has ceased to exist (400.7, 111.7, 800.4a), or none has had the ID, every rule is about objects that have,
// a [model.TheseObjects] of them, and so is every replacement effect, whose Affected is. A rule that has no scope, or a [model.Matching] one, and a replacement effect with no Affected,
// are about objects that may come to exist, so something is left. [Effects.begin] asks it of the effect it has built, and [Effects.EndAt] of those it stores, so that the two agree.
func (*Effects) noneLeft(w existing, e *effect) bool {
	if slices.ContainsFunc(e.Objects, w.Exists) {
		return false
	}
	for _, r := range e.rules {
		these, ok := r.Scope.(model.TheseObjects)
		if !ok || slices.ContainsFunc(these, w.Exists) {
			return false
		}
	}
	for _, r := range e.replacements {
		if r.Affected == nil || slices.ContainsFunc(r.Affected, w.Exists) {
			return false
		}
	}
	return true
}

// ReduceShield reduces the shield of the effect that has the id, which hasn't ended, by the damage it has prevented (615.7): once nothing is left of it, it is used up,
// and ends ([Effects.EndAt], 615.3).
func (ce *Effects) ReduceShield(w ending, g Asks, id cardtext.EffectID, n int) {
	k, _ := ce.Index(id)
	if ce.effects[k].shield -= n; ce.effects[k].shield == 0 {
		ce.EndAt(w, g, UsedUp(ce.effects[k].ID))
	}
}

// normalMaximumHandSize is a player's maximum hand size when no rule in force changes it (402.2).
const normalMaximumHandSize = 7

// MaximumHandSize returns the player's maximum hand size (402.2): seven cards, changed by each rule in force about their maximum hand size, in timestamp order (613.11),
// a static ability's that its permanent has (613.1f) and a resolution's alike. A maximum below 0 is 0 (107.1b): under Jin-Gitaxias, Core Augur the whole hand is discarded.
// None of the rules about it depend on one another (613.8): what each is about and what it does read nothing another changes.
func (*Effects) MaximumHandSize(w rulesInForce, p model.PlayerID) model.HandSize {
	held := rules.InForce[model.HandSizeRule](w)
	slices.SortStableFunc(held, func(a, b rules.Rule[model.HandSizeRule]) int { return a.Stamp.Compare(b.Stamp) }) // the walk has the resolutions' first
	size := model.HandSize{Cards: normalMaximumHandSize}
	for i := range held {
		if r := &held[i]; r.Mod.About(r.View, p) {
			size = r.Mod.Apply(size)
		}
	}
	size.Cards = max(size.Cards, 0)
	return size
}

// PlayerKeywords returns the keyword abilities the player has: those every rule in force about them gives them (613.10), Leyline of Sanctity's hexproof.
// No rule takes one away, so their order doesn't matter.
func (*Effects) PlayerKeywords(w rulesInForce, p model.PlayerID) model.KeywordSet {
	held := rules.InForce[model.PlayerKeywords](w)
	var k model.KeywordSet
	for i := range held {
		if r := &held[i]; r.Mod.About(r.View, p) {
			k |= r.Mod.Keywords
		}
	}
	return k
}

// ProtectedFrom reports whether the player has protection from the source (702.16a): a rule in force about them gives it (613.10).
// Its instances are redundant (702.16m).
func (*Effects) ProtectedFrom(w rulesInForce, p model.PlayerID, source model.ObjectID) bool {
	held := rules.InForce[model.PlayerProtection](w)
	return slices.ContainsFunc(held, func(r rules.Rule[model.PlayerProtection]) bool { return r.Mod.Protects(r.View, p, source) })
}
