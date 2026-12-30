// Package triggering keeps the abilities that trigger on what happens (603): it finds those a batch of events triggers, the delayed and reflexive ones included,
// and those the state of the game does (603.8), and puts those waiting on the stack the next time a player would receive priority. It asks the game for each thing that is another's, through the interfaces it declares.
package triggering

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// checking is what telling of a card's mistake asks, which no catalog could check (engine's Checks.Cards).
type checking interface {
	ChecksCards() bool
	Name(id model.ObjectID) string
	Report(err error)
}

// timing is what telling when an ability triggered asks.
type timing interface {
	Latest() cardtext.Timestamp // the last timestamp the game's clock gave
}

// creating is what creating a delayed or reflexive triggered ability asks.
type creating interface {
	checking
	timing
	TurnedOver(id model.ObjectID) int // the times the permanent has transformed (701.27g)
}

// viewing is what reading what a source's ability triggers on asks.
type viewing interface {
	checking
	View(source model.ObjectID, you model.PlayerID) model.View // the game as the source sees it for the player
}

// writer is what writing the triggered abilities for the fingerprint asks (see engine's writer.game).
type writer interface {
	Num(n int)
	LineOf(part string, index int)
	SeenBy(source model.ObjectID, you model.PlayerID) // the numbers written next are worked out as the source sees them, for the player
	Text(s string)
	Triggering(t *model.Triggering)
	TriggeredAbility(a *model.TriggeredAbility)
}

// sourceTraits is what telling whether an object may have an ability that triggers asks.
type sourceTraits interface {
	Zone(id model.ObjectID) model.Zone
	CardTriggers(id model.ObjectID) (model.ZoneSet, model.EventKinds) // where the abilities of its card function (113.6), and what they can trigger on
	LastKnown(id model.ObjectID) *layers.Characteristics              // nil for an object that hasn't left its zone
}

// sourceRecomputing is what comparing the sources found with every permanent that could be one asks (engine's Checks.RecomputeEvery).
type sourceRecomputing interface {
	Table() []layers.Row // the characteristics of each permanent (613), and of each emblem
	Report(err error)
}

// sourceScanning is what looking for the objects whose abilities can trigger on a batch of events asks.
type sourceScanning interface {
	sourceTraits
	sourceRecomputing
	IDs() model.ObjectID                        // how many IDs objects have had
	TriggerKinds(z model.Zone) model.EventKinds // what the abilities of the game's cards that function in the zone can trigger on (113.6)
	GrantedTriggers() model.EventKinds          // what those an effect grants a permanent or a spell can
	Count() model.PlayerID
	Listed(z model.Zone, owner model.PlayerID) []model.ObjectID // the objects in the zone, of the owner for a zone each player has their own of
	Recomputes() bool                                           // whether engine's Checks.RecomputeEvery samples this search
}

// paying is what telling which instance of an ability a spell paid for asks.
type paying interface {
	ReplicatePaid(id model.ObjectID) cardtext.AbilityKey // the instance of replicate whose cost the spell's controller paid, if any (702.56b)
}

// designating is what reading the abilities that have no source asks.
type designating interface {
	MonarchAbilities() (controller model.PlayerID, abilities []model.TriggeredAbility) // 726.2
}

// limiting is what limiting an ability that triggers only once each turn asks: whether it has this turn, which the object keeps.
type limiting interface {
	TriggeredThisTurn(id model.ObjectID, k cardtext.AbilityKey) bool
	MarkTriggered(id model.ObjectID, k cardtext.AbilityKey)
	DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool // one done once each turn stops triggering for who has done it (603.2h)
}

// unlimiting is how an ability that triggers only once each turn has not after all, as what triggered it is reversed (734.1).
type unlimiting interface {
	UnmarkTriggered(id model.ObjectID, k cardtext.AbilityKey)
}

// collecting is what collecting the abilities a batch of events triggers asks.
type collecting interface {
	limiting
	sourceScanning
	viewing
	sourceReading
	additionalReading
	paying
	designating
	timing
}

// enteringX is what reading the value of X of the spell that became a permanent asks (107.3m).
type enteringX interface {
	XOf(id model.ObjectID) int
}

// putting is what putting one triggered ability on the stack asks (603.3c-d).
type putting interface {
	enteringX
	PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID
	SetTriggered(id model.ObjectID, t *model.Triggering, at cardtext.Timestamp, x int) // what the ability on the stack was triggered by, when, and its X
	SetSourceAbility(id model.ObjectID, a objects.SourceAbility)
	SetSourceTurnedOver(id model.ObjectID, n int)                                 // what the ability on the stack counts its source's transformations from (701.27g)
	AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool // false if a choice it needs has no legal option (603.3c-d)
	RemoveObject(id model.ObjectID)
}

// ordering is what having the players put their abilities on the stack in order asks (603.3b).
type ordering interface {
	InGame(p model.PlayerID) bool
	Choose(c choices.Choice) []choices.Option
}

// stacking is what putting the waiting abilities on the stack asks.
type stacking interface {
	ordering
	putting
}

// Abilities are the triggered abilities that wait, and the delayed ones that can still trigger.
type Abilities struct {
	// pending lists the triggered abilities that have triggered and wait to be put on the stack (603.3), in the order they triggered.
	pending []pendingTrigger
	// delayed are the delayed triggered abilities that were created and can still trigger (603.7), in the order they were created.
	delayed []delayedTriggeredAbility
	// created counts the delayed triggered abilities that have been created, each of which it gives its place among them.
	created int
	// triggerings counts the abilities that have triggered, each of which it gives its ID.
	triggerings int
	// lookBack is empty but while players leave the game.
	lookBack lookBack
}

// CopyInto returns a copy of the triggered abilities for a clone, using what the other holds when it is large enough.
func (ta *Abilities) CopyInto(into Abilities) Abilities {
	c := *ta
	into.pending = append(into.pending[:0], ta.pending...)
	into.delayed = append(into.delayed[:0], ta.delayed...)
	c.pending, c.delayed = into.pending, into.delayed
	return c
}

// FingerprintTriggerings writes how many abilities have triggered.
// The mechanic is written in two places of the fingerprint: this and the abilities.
func (ta *Abilities) FingerprintTriggerings(w writer) { w.Num(ta.triggerings) }

// Fingerprint writes the abilities that wait and the delayed ones.
func (ta *Abilities) Fingerprint(w writer) {
	for i := range ta.pending {
		w.LineOf("pending", i)
		ta.pending[i].fingerprint(w)
	}
	for i := range ta.delayed {
		w.LineOf("delayed", i)
		ta.delayed[i].fingerprint(w)
	}
	ta.lookBack.fingerprint(w)
}

// Waiting returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (ta *Abilities) Waiting() []Triggered {
	triggered := make([]Triggered, len(ta.pending))
	for i, t := range ta.pending {
		triggered[i] = t.Triggered
	}
	return triggered
}

// WaitingCount returns how many triggered abilities wait to be put on the stack.
func (ta *Abilities) WaitingCount() int { return len(ta.pending) }

// ChapterPending reports whether the object is the source of a chapter ability that has triggered but not yet left the stack (715.4, 704.5s): one that waits to be put there, or is there.
func (ta *Abilities) ChapterPending(g stackReading, source model.ObjectID) bool {
	if slices.ContainsFunc(ta.pending, func(t pendingTrigger) bool { return t.Source == source && isChapter(t.ability) }) {
		return true
	}
	return slices.ContainsFunc(g.Stack(), func(id model.ObjectID) bool {
		return g.Source(id) == source && isChapter(g.Ability(id))
	})
}

// isChapter reports whether the ability, as the stack has it, is a chapter ability (715.2); nil, which a spell has, is none.
func isChapter(a objects.OnStack) bool {
	t, ok := a.(*cardtext.TriggeredDef)
	return ok && t.Ability.Chapter() > 0
}

// CeaseWaiting has those waiting to be put on the stack cease to exist, as an effect ends the combat phase (725.2a).
// Unlike [Abilities.ForgetSince], a delayed one among them has triggered, and doesn't wait again.
func (ta *Abilities) CeaseWaiting() { ta.pending = slices.Delete(ta.pending, 0, len(ta.pending)) }

// ForgetSince forgets those that triggered since n of them waited, as the game returns to the moment before an action that turns out illegal (601.2e, 734.1).
func (ta *Abilities) ForgetSince(g unlimiting, n int) { ta.ForgetBetween(g, n, len(ta.pending)) }

// ForgetBetween forgets those that triggered after from of them waited and until to of them did, keeping the later ones, as the game reverses one part of an action and
// not another (734.1). The last to have triggered are no longer counted, and the delayed ones among those forgotten haven't triggered, so they wait again (603.7b):
// a reversed action leaves no trace.
func (ta *Abilities) ForgetBetween(g unlimiting, from, to int) {
	if to == len(ta.pending) {
		ta.triggerings -= to - from
	}
	for _, t := range ta.pending[from:to] {
		if t.usedUp != nil {
			ta.awaitAgain(*t.usedUp)
		}
		if t.limited != (cardtext.AbilityKey{}) {
			g.UnmarkTriggered(t.Source, t.limited)
		}
	}
	ta.pending = slices.Delete(ta.pending, from, to)
}

// awaitAgain puts the delayed triggered ability back where it was among those that haven't triggered, which are in the order they were created.
func (ta *Abilities) awaitAgain(d delayedTriggeredAbility) {
	i, _ := slices.BinarySearchFunc(ta.delayed, d.place, func(other delayedTriggeredAbility, place int) int { return cmp.Compare(other.place, place) })
	ta.delayed = slices.Insert(ta.delayed, i, d)
}

// PutTriggersOnStack puts the triggered abilities waiting to be put on the stack on it:
// each player of order, the players in APNAP order, puts the ones they control (603.3b), in the order they choose, knowing what the players before them chose (101.4b).
// Those that trigger as it does go on waiting: putting an ability on the stack records events (603.3c-d), whose batch closes and collects the abilities they trigger
// into the list being read, and these wait for the next time a player would receive priority (603.3b). It reports whether it put any.
func (ta *Abilities) PutTriggersOnStack(g stacking, order []model.PlayerID) (put bool) {
	if len(ta.pending) == 0 {
		return false
	}
	triggered := ta.triggerings // those with a later ID trigger meanwhile
	for _, p := range order {
		c := choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionOrderTriggers}, Ordered: true}
		for _, t := range ta.pending {
			if t.controller == p && t.ID <= triggered {
				c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindTriggered, Object: t.Source, Number: t.ID, Text: t.Condition})
			}
		}
		c.Least, c.Most = len(c.Options), len(c.Options)
		for _, o := range g.Choose(c) {
			i := slices.IndexFunc(ta.pending, func(t pendingTrigger) bool { return t.ID == o.Number })
			t := ta.pending[i]
			ta.pending = slices.Delete(ta.pending, i, i+1)
			ta.putTrigger(g, t, p)
			put = true
		}
	}
	// 800.4a: an ability its controller would control after leaving the game ceases to exist.
	ta.pending = slices.DeleteFunc(ta.pending, func(t pendingTrigger) bool { return !g.InGame(t.controller) })
	return put
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its modes, if it is modal (603.3c), then their targets (603.3d);
// an ability for which no mode is chosen, or for which there is no legal choice, is removed from the stack instead.
func (ta *Abilities) putTrigger(g putting, t pendingTrigger, controller model.PlayerID) {
	id := g.PutAbility(t.Source, t.ability, controller)
	g.SetTriggered(id, t.triggering, t.at, ta.xAsEntered(g, t))
	if t.doneKey != (cardtext.AbilityKey{}) {
		g.SetSourceAbility(id, objects.NewSourceAbility(t.Source, t.doneKey))
	}
	if t.Ability == noAbilityIndex {
		g.SetSourceTurnedOver(id, t.turnedOverAtCreation) // 701.27g: since it was created, not since it was put on the stack
	}
	if !g.AnnounceAsPut(id, t.ability.Announcement(t.triggering), controller) {
		g.RemoveObject(id) // 603.3c-d
	}
}

// xAsEntered returns X for a triggered ability that triggered as its source entered: the value announced for the spell that became it (107.3m); 0 for any other.
func (ta *Abilities) xAsEntered(g enteringX, t pendingTrigger) int {
	if t.triggering == nil {
		return 0
	}
	for _, e := range t.triggering.Causes() {
		if e, ok := e.(model.EnteredZone); ok && e.Object == t.Source && e.To == model.ZoneBattlefield && e.From == model.ZoneStack {
			return g.XOf(e.Was)
		}
	}
	return 0
}

// TriggerReflexive has the reflexive triggered ability of the source, controlled by you, wait to be put on the stack, if it triggered (603.12).
func (ta *Abilities) TriggerReflexive(g creating, source model.ObjectID, you model.PlayerID, reflexive model.ReflexiveTriggering) {
	t, ok := reflexive.Triggering()
	if !ok {
		return
	}
	ta.checkTriggering(g, source, t)
	triggered := pendingTrigger{
		Source: source, Ability: noAbilityIndex, Condition: reflexive.String(), triggering: t,
		controller: you, ability: cardtext.NoAbility{}, turnedOverAtCreation: g.TurnedOver(source),
	}
	ta.number(g, &triggered)
	ta.pending = append(ta.pending, triggered)
}

// CreateDelayed creates the delayed triggered ability (603.7a): events that happened before it was created don't trigger it, as it is checked only against the batches that close later.
func (ta *Abilities) CreateDelayed(g creating, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(g, delayedTriggeredAbility{source: source, controller: controller, ability: a})
}

// CreateDelayedThisTurn is [Abilities.CreateDelayed] for an ability with the stated duration "this turn" (603.7b): it triggers each time, until [Abilities.EndThisTurnAbilities].
func (ta *Abilities) CreateDelayedThisTurn(g creating, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(g, delayedTriggeredAbility{source: source, controller: controller, ability: a, thisTurn: true})
}

func (ta *Abilities) createDelayed(g creating, d delayedTriggeredAbility) {
	if !ta.checkDelayed(g, d.source, d.ability) {
		return
	}
	ta.created++
	d.turnedOverAtCreation, d.place = g.TurnedOver(d.source), ta.created
	ta.delayed = append(ta.delayed, d)
}

// checkDelayed reports whether the delayed triggered ability the source creates as it resolves is one, which no catalog could check, and the game creates it only if it is (603.7),
// checked or not; if the game checks cards (engine's Checks.Cards), it tells why one isn't.
func (ta *Abilities) checkDelayed(g checking, source model.ObjectID, a model.TriggeredAbility) bool {
	err := a.Check()
	if err == nil && a.IsStateTrigger() {
		err = errors.New("a state trigger, which the engine checks on objects' abilities alone") // 603.8
	}
	if err == nil && a.IsTriggeredOnceEachTurn() {
		err = errors.New("once each turn, which the engine limits on objects' abilities alone")
	}
	if err == nil && a.IsDoneOnceEachTurn() {
		err = errors.New("an action done once each turn, which the engine limits on objects' abilities alone") // 603.2h
	}
	if err != nil && g.ChecksCards() {
		g.Report(fmt.Errorf("creating a delayed triggered ability of %s: %w", g.Name(source), err))
	}
	return err == nil
}

// EndThisTurnAbilities ends the delayed triggered abilities that last this turn (514.2).
func (ta *Abilities) EndThisTurnAbilities() {
	ta.delayed = slices.DeleteFunc(ta.delayed, func(d delayedTriggeredAbility) bool { return d.thisTurn })
}

// checkTriggering tells, if the game checks cards (engine's Checks.Cards), why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (ta *Abilities) checkTriggering(g checking, source model.ObjectID, t *model.Triggering) {
	if !g.ChecksCards() {
		return
	}
	if err := t.Check(); err != nil {
		g.Report(fmt.Errorf("checking a triggered ability of %s: %w", g.Name(source), err))
	}
}

// CollectTriggered has the triggered abilities the events trigger wait to be put on the stack (603.3), read of the game as it is at this call:
// after the batch of events, or, for players losing the game, before they leave it (603.10f). It forgets what [Abilities.LookBackAtPermanents] read.
func (ta *Abilities) CollectTriggered(g collecting, events []model.Event) {
	ta.pending = append(ta.pending, ta.triggered(g, events)...)
	ta.lookBack = lookBack{}
}

// triggered returns the triggered abilities the events given trigger, which just happened or, for players losing the game, are about to, in the order the events happened, then by source.
// The sources checked are the objects that exist immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, or before players leave the game (603.10f), so each source's controller and abilities, and the state its trigger condition reads,
// are those of that moment, but for what permanents see as players leave ([Abilities.LookBackAtPermanents]).
func (ta *Abilities) triggered(g collecting, events []model.Event) []pendingTrigger {
	if len(events) == 0 {
		return nil
	}
	b := batch{events: events, kinds: model.KindsOf(events...)}
	found := ta.triggeredBySources(g, &b)
	found = append(found, ta.triggerDelayed(g, &b)...)
	found = append(found, ta.triggerSourceless(g, &b)...)
	if len(found) == 0 {
		return nil
	}
	next := make([]int, len(events)+1) // where the next ability each event triggers goes, once the abilities of the events before it are counted
	for _, f := range found {
		next[f.event+1]++
	}
	for e := range events {
		next[e+1] += next[e]
	}
	triggered := make([]pendingTrigger, len(found))
	for _, f := range found {
		triggered[next[f.event]] = f.pendingTrigger
		next[f.event]++
	}
	for i := range triggered {
		ta.number(g, &triggered[i])
	}
	return triggered
}

// triggeredBySources returns the triggerings on the batch of the abilities of the objects that exist, not the delayed ones,
// by source then ability: those that can trigger on its kinds of events and function where the source is (113.6). They have yet to be numbered ([Abilities.number]).
func (ta *Abilities) triggeredBySources(g collecting, b *batch) []foundTrigger {
	var found []foundTrigger
	more := additional{g: g}
	for _, s := range ta.lookBack.split(b, ta.possibleSources(g, b)) {
		for i, ab := range s.abilities(g) {
			a, ok := ab.Def.(*cardtext.TriggeredDef)
			if !ok || !a.Zones.Has(s.zone) || a.Ability.Kinds()&b.kinds == 0 { // 113.6
				continue
			}
			if _, ok := a.Ability.ReplicateCost(); ok && ab.Key != g.ReplicatePaid(s.id) {
				continue // each instance triggers for the payments made for it alone, so none for a cost not paid (702.56a, 702.56b)
			}
			once := a.Ability.IsTriggeredOnceEachTurn()
			if once && g.TriggeredThisTurn(s.id, ab.Key) {
				continue
			}
			t := pendingTrigger{Source: s.id, Ability: i, controller: s.controller(g), ability: a}
			if a.Ability.IsDoneOnceEachTurn() {
				if g.DoneThisTurn(objects.NewSourceAbility(s.id, ab.Key), t.controller) {
					continue // 603.2h
				}
				t.doneKey = ab.Key
			}
			triggered := ta.triggers(g, b, s, t, a.Ability)
			if s.zone == model.ZoneBattlefield { // only the abilities of permanents trigger additional times (603.2d)
				triggered = more.add(triggered)
			}
			if once && len(triggered) > 0 {
				triggered = onlyOnce(g, triggered, ab.Key)
			}
			found = append(found, triggered...)
		}
	}
	return found
}

// onlyOnce returns the first of the triggerings of an ability that triggers only once each turn, which has then triggered: the others are not triggered, those
// that would be additional ones (603.2d) included.
func onlyOnce(g limiting, triggered []foundTrigger, k cardtext.AbilityKey) []foundTrigger {
	g.MarkTriggered(triggered[0].Source, k)
	first := triggered[0]
	first.limited = k
	return []foundTrigger{first}
}

// number gives the triggering its ID, which tells it from the others (603.2c), and notes when it triggered.
func (ta *Abilities) number(g timing, t *pendingTrigger) {
	ta.triggerings++
	t.ID, t.at = ta.triggerings, g.Latest()
}

// triggers returns the ability of a card, a, once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (ta *Abilities) triggers(g viewing, b *batch, s possibleSource, t pendingTrigger, a *model.TriggeredAbility) []foundTrigger {
	if s.entered && s.left {
		return nil // it was in its zone neither immediately before nor immediately after the batch
	}
	return ta.triggersOn(g, t, *a, b.seenBy(s))
}

// triggersOn returns the triggerings of the ability on the events its source sees, in the order of their first events, with the condition of the intervening "if" clause holding (603.4).
// t is the pending trigger each one is, but for what it determined.
func (ta *Abilities) triggersOn(g viewing, t pendingTrigger, a model.TriggeredAbility, seen model.Batch) []foundTrigger {
	v := g.View(t.Source, t.controller)
	triggerings := a.Triggers(v, seen)
	var found []foundTrigger
	for i := range triggerings {
		if triggerings[i].If(v) {
			t.triggering = &triggerings[i]
			ta.checkTriggering(g, t.Source, t.triggering)
			t.Condition = a.String()
			found = append(found, foundTrigger{t, t.triggering.First()})
		}
	}
	return found
}

// triggerDelayed returns the delayed triggered abilities the batch triggers, each at its first triggering only, which it then forgets, but for one that lasts this turn (603.7b).
func (ta *Abilities) triggerDelayed(g viewing, b *batch) []foundTrigger {
	var found []foundTrigger
	remaining := ta.delayed[:0]
	for _, d := range ta.delayed {
		if d.ability.Kinds()&b.kinds == 0 {
			remaining = append(remaining, d)
			continue
		}
		triggered := ta.triggersOn(g, d.pending(), d.ability, model.Batch{Events: b.events})
		switch {
		case d.thisTurn: // 603.7b
			found = append(found, triggered...)
			remaining = append(remaining, d)
		case len(triggered) == 0:
			remaining = append(remaining, d)
		default:
			used := d
			triggered[0].usedUp = &used
			found = append(found, triggered[0]) // 603.7b
		}
	}
	clear(ta.delayed[len(remaining):])
	ta.delayed = remaining
	return found
}

// triggerSourceless returns the triggerings on the batch of the abilities that have no source, those a designation comes with (726.2).
func (ta *Abilities) triggerSourceless(g collecting, b *batch) []foundTrigger {
	controller, abilities := g.MonarchAbilities()
	var found []foundTrigger
	for _, a := range abilities {
		if a.Kinds()&b.kinds == 0 {
			continue
		}
		t := pendingTrigger{Source: 0, Ability: noAbilityIndex, controller: controller, ability: cardtext.NoAbility{}}
		found = append(found, ta.triggersOn(g, t, a, model.Batch{Events: b.events})...)
	}
	return found
}

// possibleSources returns the objects with an ability that can trigger on the kinds of events of the batch and that functions in the zone they are in, or left in the batch (113.6),
// in the order they became objects. For the state triggers, the batch has no event and their kind alone ([Abilities.CollectStateTriggers]). It looks only through the zones where one of the game's cards has such an ability,
// and not through hands and libraries: engine's NewCatalog rejects an ability functioning there, as the engine has nothing yet that shows all players such a card (603.2f).
// It also looks through the permanents and the stack if an effect may grant an object there such an ability now, as the [layers.Summary] of the generation counts them (613.1f).
//
// TODO(#155): a permanent that stays on the battlefield doesn't look back at an ability that a permanent that left in the batch granted it, such as a "dies" ability (603.10a), for two reasons:
// the summary is the one after the batch, so the pre-filter doesn't look for it, and [Abilities.triggered] reads the abilities such a source has after the batch, which no longer include it.
// Both need the table from before the batch. No card grants one.
func (ta *Abilities) possibleSources(g sourceScanning, b *batch) []possibleSource {
	var sources []possibleSource
	entered := g.IDs() // the first object that entered a zone in the batch: the later ones did too
	for _, e := range b.events {
		switch e := e.(type) { //nolint:gochecksumtype // only the zone changes tell which objects may trigger
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			var granted model.EventKinds
			if e.From == model.ZoneBattlefield {
				granted = ta.lastKnownTriggerKinds(g, e.Object)
			}
			if ta.mayTrigger(g, e.Object, b.kinds, granted) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		default: // the other events move no object
		}
	}
	granted := g.GrantedTriggers()
	for _, z := range [...]model.Zone{model.ZoneBattlefield, model.ZoneGraveyard, model.ZoneStack, model.ZoneExile, model.ZoneCommand} {
		kinds := g.TriggerKinds(z)
		if z == model.ZoneBattlefield || z == model.ZoneStack {
			kinds |= granted
		}
		if kinds&b.kinds == 0 {
			continue
		}
		owners := model.PlayerID(1) // any owner stands for all in a zone all players share
		if objects.ListedByOwner(z) {
			owners = g.Count()
		}
		for p := range owners {
			for _, id := range g.Listed(z, p) {
				if ta.mayTrigger(g, id, b.kinds, granted) {
					sources = append(sources, possibleSource{id: id, zone: z})
				}
			}
		}
	}
	for i := range sources {
		sources[i].entered = sources[i].id >= entered
	}
	slices.SortFunc(sources, bySource)
	if g.Recomputes() {
		ta.recomputeSources(g, b, sources)
	}
	return sources
}

// mayTrigger reports whether the object may have a triggered ability that functions in the zone it is in, or last was in, and can trigger on the kinds of events:
// one printed on its card, or, for a permanent or a spell, one an effect may grant it (613.1f), of the granted kinds. A permanent that left the battlefield was last there,
// so a granted "dies" ability counts.
func (ta *Abilities) mayTrigger(g sourceTraits, id model.ObjectID, kinds, granted model.EventKinds) bool {
	zone := g.Zone(id)
	zones, printed := g.CardTriggers(id)
	return printed&kinds != 0 && zones.Has(zone) || (zone == model.ZoneBattlefield || zone == model.ZoneStack) && granted&kinds != 0
}

// lastKnownTriggerKinds returns the kinds of events the triggered abilities the permanent had as it left the battlefield can trigger on, granted ones included (603.10a, 608.2h):
// what it had immediately before the event, but for what another move of the same event had already taken from it (zonechange.takeOut).
//
// TODO(#155): that is a known gap, not intended behavior: when two permanents leave together and one grants the other a "dies" ability, the grantee can lose it to the earlier move before its own
// last known information is taken (603.10a).
func (ta *Abilities) lastKnownTriggerKinds(g sourceTraits, id model.ObjectID) model.EventKinds {
	var kinds model.EventKinds
	if c := g.LastKnown(id); c != nil {
		for _, ab := range c.Abilities {
			if a, ok := ab.Def.(*cardtext.TriggeredDef); ok {
				kinds |= a.Ability.Kinds()
			}
		}
	}
	return kinds
}

// recomputeSources compares the possible sources of a batch's triggered abilities, which [Abilities.possibleSources] looks for among the permanents only where the catalog
// or the summary counts an ability on the batch's kinds of events, with every permanent that has one functioning on the battlefield, as the layers give them (603.2, 613.1f):
// a static ability that grants a triggered ability the catalog doesn't count ([cardtext.Face].GrantsTriggers) leaves a permanent out.
func (ta *Abilities) recomputeSources(g sourceRecomputing, b *batch, sources []possibleSource) {
	for _, r := range g.Table() {
		if r.State.Zone != model.ZoneBattlefield || slices.ContainsFunc(sources, func(s possibleSource) bool { return s.id == r.ID }) {
			continue
		}
		for _, ab := range r.Characteristics.Abilities {
			if a, ok := ab.Def.(*cardtext.TriggeredDef); ok && a.Zones.Has(model.ZoneBattlefield) && a.Ability.Kinds()&b.kinds != 0 {
				g.Report(fmt.Errorf("%w: possible sources: object %d (%s) has a triggered ability on what is checked and isn't one", layers.ErrRecomputed, r.ID, r.Characteristics.Name))
				return
			}
		}
	}
}
