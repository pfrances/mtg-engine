package engine

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The mechanic of effects keeps the continuous effects that resolving spells and abilities create (611.2), their shields (615.7) and the designations (701.15b):
// it creates them, ends them, and says what the rules in force about a player come to (613.10, 613.11).
// It asks the game for each thing that is another's, through the interfaces below.

// effectIDs is which IDs are those of an object that still exists (400.7).
type effectIDs interface {
	Exists(id ObjectID) bool
}

// effectStale is how the layers are told that what they read changed.
type effectStale interface {
	LayersChanged()
}

// effectBatch is how what happens at once is bracketed (603.2).
type effectBatch interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
}

// effectConditions is what reading the condition of "for as long as" asks (611.2b).
type effectConditions interface {
	BattlefieldLayers() []layers.Row // read only
	// ViewOfTable returns the game as the source sees it for the player, the objects read from the table.
	ViewOfTable(source ObjectID, you PlayerID, table []layers.Row) model.View
}

// effectEnding is what ending effects asks.
type effectEnding interface {
	effectIDs
	effectStale
	effectBatch
	effectConditions
}

// scopeMatcher is the game as a source sees it, which says which objects a filter of its matches.
type scopeMatcher interface {
	Matches(f *ObjectFilter, id ObjectID) bool
}

// effectScopes is what determining the objects of an effect that begins asks (611.2c).
type effectScopes interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	Exists(id ObjectID) bool
	IDs() ObjectID // every ID an object has had is below it
	Zone(id ObjectID) model.Zone
	Matcher(source ObjectID, you PlayerID) scopeMatcher
}

// effectBeginning is what a new effect takes of the game: the turn it is created in and its timestamp.
type effectBeginning interface {
	Number() int
	CanApply(source ObjectID, r model.ScopedRulesMod) bool // whether a rule about casting can be applied (601.3)
	Tick() cardtext.Timestamp
}

// effectCreation is what creating an effect asks.
type effectCreation interface {
	effectScopes
	effectBeginning
	effectStale
	effectBatch
}

// shieldWatching is what telling which damage a shield applies to asks (615.7).
type shieldWatching interface {
	View(source ObjectID, you PlayerID) model.View
	Controller(id ObjectID) PlayerID
}

// shieldChoices is what having the players choose which damage their shields prevent asks (615.7, 101.4).
type shieldChoices interface {
	shieldWatching
	Active() PlayerID
	APNAPRank(active, p PlayerID) int
	Chosen(c Choice) []int
}

// handSizeRules is what a player's maximum hand size asks: the rules in force about maximum hand sizes (402.2).
type handSizeRules interface {
	HandSizeRules() []rules.Rule[model.HandSizeRule]
}

// playerKeywordRules is what a player's keyword abilities ask: the rules in force that give players some (613.10).
type playerKeywordRules interface {
	PlayerKeywordRules() []rules.Rule[model.PlayerKeywords]
}

// manaSpendingRules is what how a player may spend mana asks: the rules in force about spending it (609.4b).
type manaSpendingRules interface {
	SpendManaRules() []rules.Rule[model.SpendMana]
}

// continuousEffects are the continuous effects and designations of a game.
type continuousEffects struct {
	// effects lists the continuous effects created by resolving spells and abilities that haven't ended (611.2), in the order they were created: their timestamp order (613.7b).
	effects []effect
	// designations lists the designations objects have that haven't ended (701.15b), in the order they were given.
	designations []designation
	// effectsMade counts the continuous effects created, for their ids.
	effectsMade int
}

// shieldLimit is the most of one damage the shield of the effect prevents, as the player it is around chose (615.7).
type shieldLimit struct {
	from cardtext.EffectID
	most int
}

// shieldedDamage is the damage events of a batch a shield applies to, those of [damage.dealDamage] by index, with the player who chooses which of it the shield prevents.
type shieldedDamage struct {
	k       int // the shield, by index of [continuousEffects].effects
	events  []int
	chooser PlayerID
}

// effectsWriter is how the effects and designations are written in the fingerprint of the game.
type effectsWriter interface {
	Num(n int)
	Line(part string)
	LineOf(part string, index int)
	Effect(e *effect)
	Designation(d *designation)
}

// copyInto returns a copy of the effects and designations, in what the other holds already when it is large enough.
// The slices of an effect are shared, as nothing changes them once it is created: only what is left of its shield, a value, changes.
func (ce *continuousEffects) copyInto(into continuousEffects) continuousEffects {
	c := *ce
	c.effects = refill(into.effects, ce.effects)
	c.designations = refill(into.designations, ce.designations)
	return c
}

// fingerprintMade writes how many effects have been created. The mechanic is written in two places of the fingerprint: this, and the effects with the designations.
func (ce *continuousEffects) fingerprintMade(w effectsWriter) { w.Num(ce.effectsMade) }

// fingerprint writes the effects and the designations.
func (ce *continuousEffects) fingerprint(w effectsWriter) {
	for i := range ce.effects {
		w.LineOf("effects", i)
		w.Effect(&ce.effects[i])
	}
	w.Line("designations")
	sorted := sortedDesignations(ce.designations)
	for i := range sorted {
		w.Designation(&sorted[i])
	}
}

// sortedDesignations returns the designations by holder, who gave them, then kind: the order they were given in is no part of the game,
// so that two histories that come to the same game have the same fingerprint.
func sortedDesignations(ds []designation) []designation {
	if len(ds) < 2 {
		return ds
	}
	sorted := slices.Clone(ds)
	slices.SortFunc(sorted, func(a, b designation) int {
		return cmp.Or(cmp.Compare(a.holder, b.holder), cmp.Compare(a.by, b.by), cmp.Compare(a.kind, b.kind))
	})
	return sorted
}

// create is where a continuous effect begins, the one place a resolution's effect is made (611.2): the effect that source, as the spell or ability of player you resolves, has for
// the continuous effect c, lasting as long as until says. It returns nothing, and makes nothing if nothing is left of the effect ([continuousEffects.noneLeft]):
//   - the objects of c.Objects that its modifications affect are determined now, and are the same afterwards (611.2c): the permanents of a [model.TheseObjects] that are still there,
//     or the objects that match a [model.Matching]. c.Objects is one whenever there are modifications. A rules modification keeps its own scope, which it is read against
//     when the rule applies, and which is every object if it has none; a [model.DamageCantBePrevented] with one is a mistake in the card, which panics, as the engine reads it of all damage;
//   - its values are fixed (611.2d), so one that is [model.Dynamic] is a mistake in the card, which panics;
//   - a replacement effect of it watches the events its [model.ScopedReplacement] says it is about, whatever the type of event ([model.Proposed]).
//     An effect that is none, and one whose This is set, which belongs to a static ability, are mistakes in the card, which panic;
//   - the Shield of its prevention effect ([model.PreventTheNext]) is what is left of its shield from then on, which the effect alone keeps, and the effect lasts until it is
//     used up too (615.3, 615.7). A shield is the whole of its effect, so that nothing else ends with it: a shield beside a modification, a rule or another replacement
//     effect, and a negative one, are mistakes in the card, which panic. A card needing a shield and something else creates each as its own effect;
//   - a [model.Duration] with Next is for an effect that has cost effects, or [model.DoesntUntap] about [model.TheseObjects], and nothing else, as only casting a spell and an untap step end such an effect
//     before its point does ([continuousEffects.endAt], momentUsedUp): any other is a mistake in the card too. A shield is next by create, not by its Duration.
//
// A static ability it grants that applies in a layer has its effect generated as the ability is gained (the layers' applyLayer), from then on (613.1f, 604.2).
// TODO(#193): 800.4b, control that would go to a player who has left the game doesn't: it goes only to the player the effect is for today, who can't have left as their resolution creates it.
func (ce *continuousEffects) create(g effectCreation, source ObjectID, you PlayerID, until model.Duration, c model.Continuous) {
	if until.Next && !canBeUsedUp(c) {
		panic("a resolution's effect for its next occurrence only has Mods or Replacements, or no rules, or rules the engine doesn't use up: only cost effects, and DoesntUntap of TheseObjects, are") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	if len(c.Mods) > 0 && c.Objects == nil {
		panic("a resolution's modification has no objects to modify: say them in the Objects of the effect (611.2c)") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	p := cardtext.CompileMods(c.Mods)
	if p.Reads != 0 {
		panic("a resolution's modification has a Dynamic value: evaluate it at resolution and pass it as Fixed (608.2h, 611.2d)") //nolint:forbidigo // a card that makes this mistake is a bug in the card, found the first time it resolves
	}
	var objects []ObjectID
	if len(p.Mods) > 0 {
		objects = ce.affectedAtStart(g, source, you, c.Objects)
	}
	if len(objects) == 0 {
		p = cardtext.Parts{}
	}
	// A rule about casting that can't be applied is left out, and the rest created ([castRules.checkCasting]); the other broken data of a resolution's effect panics, until #114 has the catalog check it.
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
		Source: source, You: you, Objects: objects, Parts: p, rules: applied, replacements: replacements, shield: shield, until: durationOf(you, g.Number(), until),
	}
	e.until.next = e.until.next || shield > 0
	if ce.noneLeft(g, &e) {
		return
	}
	ce.effectsMade++
	e.ID, e.Timestamp = cardtext.EffectID(ce.effectsMade), g.Tick()
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	ce.effects = append(ce.effects, e)
	g.LayersChanged()
}

// affectedAtStart returns the objects that a scope says an effect that modifies the characteristics or control of objects affects as it begins (611.2c).
func (*continuousEffects) affectedAtStart(g effectScopes, source ObjectID, you PlayerID, scope model.Scope) []ObjectID {
	switch s := scope.(type) {
	case model.TheseObjects:
		var permanents []ObjectID
		for _, id := range s {
			if g.IsPermanent(id) {
				permanents = append(permanents, id)
			}
		}
		return permanents
	case model.Matching:
		v := g.Matcher(source, you)
		zones := cardtext.ZonesOf(s)
		var matching []ObjectID
		for id := ObjectID(1); id < g.IDs(); id++ {
			if g.Exists(id) && zones.Has(g.Zone(id)) && v.Matches(&s.Filter, id) {
				matching = append(matching, id)
			}
		}
		return matching
	}
	return nil
}

// effectIndex returns the index in [continuousEffects].effects of the effect that has the id, and false if there is none: it has ended.
func (ce *continuousEffects) effectIndex(id cardtext.EffectID) (int, bool) {
	k := slices.IndexFunc(ce.effects, func(e effect) bool { return e.ID == id })
	return k, k >= 0
}

// shieldLeft returns what is left of the shield of the effect that has the id (615.7), 0 if it is no shield or has ended.
func (ce *continuousEffects) shieldLeft(id cardtext.EffectID) int {
	if k, ok := ce.effectIndex(id); ok {
		return ce.effects[k].shield
	}
	return 0
}

// count returns how many effects are stored, and layered the part the layers apply of the one at the index, in the order they were created (613.7b).
func (ce *continuousEffects) count() int                   { return len(ce.effects) }
func (ce *continuousEffects) layered(i int) *layers.Effect { return &ce.effects[i].Effect }

// appendRulesEffects appends to dst the effects that have modifications of the rules of the game (613.11), in the order they were created.
func (ce *continuousEffects) appendRulesEffects(dst []rules.Effect) []rules.Effect {
	for i := range ce.effects {
		if e := &ce.effects[i]; len(e.rules) > 0 {
			dst = append(dst, rules.Effect{Ref: rules.Ref{Origin: rules.OriginEffect, Source: e.Source, Effect: e.ID}, You: e.You, Stamp: layers.EffectStamp(e.Timestamp), Mods: e.rules})
		}
	}
	return dst
}

// rulesEffects returns the effects that have modifications of the rules of the game (613.11), in the order they were created.
func (ce *continuousEffects) rulesEffects() []rules.Effect {
	var rs []rules.Effect
	for i := range ce.effects {
		if e := &ce.effects[i]; len(e.rules) > 0 {
			rs = append(rs, rules.Effect{Ref: rules.Ref{Origin: rules.OriginEffect, Source: e.Source, Effect: e.ID}, You: e.You, Stamp: layers.EffectStamp(e.Timestamp), Mods: e.rules})
		}
	}
	return rs
}

// appendReplacements appends to dst the replacement and prevention effects of the effects (614.1, 615.1), in the order of the effects, each with whose events it watches.
func (ce *continuousEffects) appendReplacements(dst []replacement.Scoped) []replacement.Scoped {
	for i := range ce.effects {
		e := &ce.effects[i]
		for _, r := range e.replacements {
			dst = append(dst, replacement.Scoped{Affected: r.Affected, Players: r.Players, InForce: replacement.InForce{Effect: r.Effect, Source: e.Source, You: e.You, From: e.ID}})
		}
	}
	return dst
}

// designate gives a designation to its holder, unless the player it is by has given the holder one of that kind already: goaded by the same player again has no effect (701.15d).
func (ce *continuousEffects) designate(d designation) {
	for _, had := range ce.designations {
		if had.kind == d.kind && had.holder == d.holder && had.by == d.by {
			return
		}
	}
	ce.designations = append(ce.designations, d)
}

// isGoaded reports whether the object is goaded (701.15b); false for an ID no object has had, and for an object that has ceased to exist, whose designation
// is dropped only as the batch closes (400.7).
func (ce *continuousEffects) isGoaded(g effectIDs, id ObjectID) bool {
	return g.Exists(id) && slices.ContainsFunc(ce.designations, func(d designation) bool { return d.kind == designationGoaded && d.holder == id })
}

// endAt ends the continuous effects created by resolutions (611.2), and the designations, that end at the moment, and is the only place they end.
// An effect ends by its duration ([duration.at]), by a condition that no longer holds as a batch closes (611.2b, momentBatchCloses),
// by being used up (an effect for the next occurrence only ends once the code that applied it says so, momentUsedUp, which an occurrence that doesn't apply it never does,
// and a shield once the damage it has prevented leaves nothing of it, 615.7;
// one used for some of its objects alone ends for those, and goes on for the others, [effect.restOf]),
// and by its player leaving the game if it gives them control of objects (800.4a, momentLeftGame): what it gave goes back at once.
// A designation ends by its duration alone: the goad of a player who has left the game lasts until their turn would have begun (701.15a, 800.4m, 800.4k).
// The layers read no designation, so the end of one doesn't tell them.
// It removes an effect whole and never changes one: what is left of an effect used up for some of its objects is a new effect, which takes its place.
// Every effect it ends starts a new generation, like every effect created ([settling.layersChanged]).
// It brackets itself and tells the layers only when something ended: no caller needs to know about batches, and one inside a batch (a batch closing, leave's bracket,
// the cleanup step's) makes the bracket join that batch.
// The effects apply in timestamp order whatever their condition (613.7): an effect whose condition doesn't hold any longer is ended here before the layers are read again.
//
// As a batch closes it first drops the effects that can no longer apply to anything, which no rule ends, as one about objects that have ceased to exist applies to nothing (400.7, 111.7):
// every object of the effect has ceased to exist, and every rule and replacement effect it has is about objects that have ([continuousEffects.noneLeft]). It drops the designations of an object that has ceased to exist too.
// The layers are told of what it dropped right after, and before a condition reads the table, so that the condition reads the table of the new generation and not a stale one.
// It runs before anything else of [settling.settle] reads the table of the battlefield ([layers.Layers.BattlefieldLayers]): a creature that dies under an effect that lasts until end of turn
// would otherwise cost a second table, once the effect is dropped.
//   - An effect that has a rule with no scope, or a [model.Matching] one, or a replacement effect with no Affected, is never dropped: it may apply to objects that don't exist yet.
//     That can't leave what [layers.Layers.Summary] deduces from the parts of effects (control, abilities, layers) stuck: a part's objects are always determined as the effect begins,
//     a Matching included (611.2c), so only an effect that combines modifications with such a rule or replacement and lasts until the end of the game could. No catalog card does.
//   - It drops an effect whole, never a part of one: a part whose objects have all ceased to exist applies to nothing, so it may stay with the parts that still apply (611.2c).
//     Only being used up ends a part by itself, and what is left of the effect is then a new effect with an id of its own, whose rules may have other places among its rules:
//     a [rules.Ref], which names a rule by its effect and its place (a permission cast through, and the number of spells cast through it), never names one of the new effect's by an old ref.
//   - An object a resolution modifies has its last known information taken as it leaves its zone, whichever it is ([zoneChanges.takeOut]), so dropping an effect once all its objects
//     are gone changes none of them after the fact (608.2h).
//   - 400.7h: the permission to cast a card is about the card, and still applies once the cast has moved it to the stack, until it is paid for (601.2h):
//     no batch may close between the two, or this drops the permission before the cost is paid.
//   - TODO(#216): 400.7a, an effect on a permanent spell continues on the permanent it becomes. It must move there in the same batch, before the game settles, or this drops it.
func (ce *continuousEffects) endAt(g effectEnding, m moment) {
	if len(ce.effects) == 0 && len(ce.designations) == 0 {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	if m.kind == momentUsedUp && m.objects != nil && ce.useUpFor(g, m.effect, m.objects) {
		return
	}
	if m.kind == momentBatchCloses {
		var dropped bool
		ce.effects, dropped = compact(ce.effects, func(e *effect) bool { return ce.noneLeft(g, e) })
		if dropped {
			g.LayersChanged()
		}
		ce.designations, _ = compact(ce.designations, func(d *designation) bool { return !g.Exists(d.holder) })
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
			return e.Parts.In(cardtext.LayerControl) && e.You == m.player // 800.4a
		case m.kind == momentBatchCloses && e.until.asLongAs != nil:
			if table == nil {
				table = g.BattlefieldLayers()
			}
			return !e.until.asLongAs(g.ViewOfTable(e.Source, e.You, table)) // an effect doesn't begin again once it has ended, even if its condition holds again later
		}
		return false
	})
	if ended {
		g.LayersChanged()
	}
	ce.designations, _ = compact(ce.designations, func(d *designation) bool { return d.until.at(m) })
}

// useUpFor ends the effect for the next occurrence only that has the id, for the objects an occurrence used it for, and reports whether something is left of it:
// it then puts what is left of it ([effect.restOf]) in its place, as a new effect with an id of its own, and the layers are told. It reports false, and changes nothing, if nothing is left, which [continuousEffects.endAt] then ends whole.
func (ce *continuousEffects) useUpFor(g effectStale, id cardtext.EffectID, used []ObjectID) bool {
	for i := range ce.effects {
		if e := &ce.effects[i]; e.ID == id && e.until.next {
			rest, ok := e.restOf(used)
			if ok {
				ce.effectsMade++
				rest.ID = cardtext.EffectID(ce.effectsMade)
				ce.effects[i] = rest
				g.LayersChanged()
			}
			return ok
		}
	}
	return false
}

// noneLeft reports whether nothing is left of the effect: every object has ceased to exist (400.7, 111.7, 800.4a), or none has had the ID, every rule is about objects that have,
// a [model.TheseObjects] of them, and so is every replacement effect, whose Affected is. A rule that has no scope, or a [model.Matching] one, and a replacement effect with no Affected,
// are about objects that may come to exist, so something is left. [continuousEffects.create] asks it of the effect it has built, and [continuousEffects.endAt] of those it stores, so that the two agree.
func (*continuousEffects) noneLeft(g effectIDs, e *effect) bool {
	if slices.ContainsFunc(e.Objects, g.Exists) {
		return false
	}
	for _, r := range e.rules {
		these, ok := r.Scope.(model.TheseObjects)
		if !ok || slices.ContainsFunc(these, g.Exists) {
			return false
		}
	}
	for _, r := range e.replacements {
		if r.Affected == nil || slices.ContainsFunc(r.Affected, g.Exists) {
			return false
		}
	}
	return true
}

// chooseShielded has the player a prevention shield is around, or its permanent's controller, choose which damage the shield prevents (615.7), for each shield that applies
// to damage from two or more sources, dealt at once, and more than what is left of it: the options are the damage, each one its source with its amount, and as many are chosen
// as the shield has left, each option no more times than its amount. The choices are made in APNAP order of the players (101.4), those of one player in the order of the shields.
// Each event then prevents no more with the shield than what was chosen for it ([damage.prevented]).
// Damage that can't be prevented asks nothing (615.12), as the shield prevents none of it ([damage.preventsNothing]), which its caller sees to.
// TODO(#297, 615.7): the choice is made from the amounts the events propose as the batch starts, so that damage a doubling applied before the shield makes bigger is limited to the amount chosen.
func (ce *continuousEffects) chooseShielded(g shieldChoices, events []replacement.Process[model.ProposedDamage]) {
	var shielded []shieldedDamage
	for k := range ce.effects {
		if d, ok := ce.shieldedDamage(g, k, events); ok {
			shielded = append(shielded, d)
		}
	}
	slices.SortStableFunc(shielded, func(a, b shieldedDamage) int {
		return g.APNAPRank(g.Active(), a.chooser) - g.APNAPRank(g.Active(), b.chooser)
	})
	limits := make([][]shieldLimit, len(events))
	for _, d := range shielded {
		options := make([]Option, len(d.events))
		for j, i := range d.events {
			options[j] = Option{Kind: OptionKindObject, Object: events[i].Event.Source, Number: events[i].Event.Amount}
		}
		affected, _ := events[d.events[0]].Event.Affected()
		left := ce.effects[d.k].shield
		chosen := g.Chosen(Choice{Player: d.chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionPreventDamage}, Options: options, Least: left, Most: left, MoreThanOnce: true})
		for j, i := range d.events {
			limits[i] = append(limits[i], shieldLimit{from: ce.effects[d.k].ID, most: choosing.TimesChosen(chosen, j)})
		}
	}
	for i := range events {
		if len(limits[i]) > 0 {
			events[i].Prevent = limitedBy(limits[i], events[i].Prevent)
		}
	}
}

// shieldedDamage returns the events the shield of the effect, by index, applies to, if it is one that prevents damage from two or more of them, more than what is left of it.
func (ce *continuousEffects) shieldedDamage(g shieldWatching, k int, events []replacement.Process[model.ProposedDamage]) (shieldedDamage, bool) {
	e := &ce.effects[k]
	d := shieldedDamage{k: k}
	total := 0
	if e.shield == 0 {
		return d, false
	}
	for i := range events {
		j := slices.IndexFunc(events[i].Effects, func(x replacement.Of[model.ProposedDamage]) bool { return x.From == e.ID })
		if j < 0 || !events[i].Effects[j].Replacement.Applies(g.View(events[i].Effects[j].Source, events[i].Effects[j].You), events[i].Event) {
			continue
		}
		d.events, total = append(d.events, i), total+events[i].Event.Amount
		if affected, player := events[i].Event.Affected(); affected != 0 {
			d.chooser = g.Controller(affected)
		} else {
			d.chooser = player
		}
	}
	return d, len(d.events) >= 2 && total > e.shield
}

// limitedBy returns the prevention of damage by [damage.prevented], limited for each shield of the limits to the most chosen for it.
func limitedBy(limits []shieldLimit, prevent replacement.Prevention[model.ProposedDamage]) replacement.Prevention[model.ProposedDamage] {
	return func(g replacement.Shields, x *replacement.Of[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
		if i := slices.IndexFunc(limits, func(l shieldLimit) bool { return l.from == x.From }); i >= 0 {
			after.Amount = before.Amount - min(before.Amount-after.Amount, limits[i].most)
		}
		return prevent(g, x, before, after)
	}
}

// reduceShield reduces the shield of the effect that has the id, which hasn't ended, by the damage it has prevented (615.7): once nothing is left of it, it is used up,
// and ends ([continuousEffects.endAt], 615.3).
func (ce *continuousEffects) reduceShield(g effectEnding, id cardtext.EffectID, n int) {
	k, _ := ce.effectIndex(id)
	if ce.effects[k].shield -= n; ce.effects[k].shield == 0 {
		ce.endAt(g, usedUp(ce.effects[k].ID))
	}
}

// normalMaximumHandSize is a player's maximum hand size when no rule in force changes it (402.2).
const normalMaximumHandSize = 7

// maximumHandSize returns the player's maximum hand size (402.2): seven cards, changed by each rule in force about their maximum hand size, in timestamp order (613.11),
// a static ability's that its permanent has (613.1f) and a resolution's alike. A maximum below 0 is 0 (107.1b): under Jin-Gitaxias, Core Augur the whole hand is discarded.
// None of the rules about it depend on one another (613.8): what each is about and what it does read nothing another changes.
func (*continuousEffects) maximumHandSize(g handSizeRules, p PlayerID) model.HandSize {
	held := g.HandSizeRules()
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

// playerKeywords returns the keyword abilities the player has: those every rule in force about them gives them (613.10), Leyline of Sanctity's hexproof.
// No rule takes one away, so their order doesn't matter.
func (*continuousEffects) playerKeywords(g playerKeywordRules, p PlayerID) model.KeywordSet {
	held := g.PlayerKeywordRules()
	var k model.KeywordSet
	for i := range held {
		if r := &held[i]; r.Mod.About(r.View, p) {
			k |= r.Mod.Keywords
		}
	}
	return k
}

// spendingNow is [spending] for a call that has walked no rules in force: a payment as a spell or ability resolves (608.2d).
func (*continuousEffects) spendingNow(g manaSpendingRules, p PlayerID) model.SpendAsThough {
	return spending(g.SpendManaRules(), p)
}
