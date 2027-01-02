// Package triggering keeps the abilities that trigger on what happens (603): it finds those a batch of events triggers, the delayed and reflexive ones included,
// and those the state of the game does (603.8), and puts those waiting on the stack the next time a player would receive priority.
//
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package triggering

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Asks is what the triggered abilities ask of the others: of the mechanics, of the driver and of the game's checks.
type Asks interface {
	ChecksCards() bool                                                                                   // whether the game tells of a card's mistake, which no catalog could check (engine's Checks.Cards)
	PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID // on top of the stack (603.3)
	AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool                        // false if a choice it needs has no legal option (603.3c-d)
	RemoveObject(id model.ObjectID)                                                                      // an ability for which there is none (603.3c-d)
	MonarchAbilities() (controller model.PlayerID, abilities []model.TriggeredAbility)                   // 726.2
	Choose(c choices.Choice) []choices.Option                                                            // the order a player puts their abilities on the stack in (603.3b)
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

// KeepsRevealed reports whether an ability of the card that keeps it revealed (701.20a) waits to be put on the stack or is on it.
func (ta *Abilities) KeepsRevealed(w *world.State, card model.ObjectID) bool {
	keeps := func(source model.ObjectID, t *model.Triggering) bool {
		return source == card && t != nil && t.KeepsSourceRevealed()
	}
	return slices.ContainsFunc(ta.pending, func(t pendingTrigger) bool { return keeps(t.Source, t.triggering) }) ||
		slices.ContainsFunc(w.Objects.Stack(), func(id model.ObjectID) bool {
			o := w.Objects.Object(id)
			return keeps(o.Source, o.Triggering())
		})
}

// ChapterPending reports whether the object is the source of a chapter ability that has triggered but not yet left the stack (715.4, 704.5s): one that waits to be put there, or is there.
func (ta *Abilities) ChapterPending(w *world.State, source model.ObjectID) bool {
	if slices.ContainsFunc(ta.pending, func(t pendingTrigger) bool { return t.Source == source && isChapter(t.ability) }) {
		return true
	}
	return slices.ContainsFunc(w.Objects.Stack(), func(id model.ObjectID) bool {
		o := w.Objects.Object(id)
		return o.Source == source && isChapter(o.Ability())
	})
}

// isChapter reports whether the ability, as the stack has it, is a chapter ability (715.2); nil, which a spell has, is none.
func isChapter(a objects.OnStack) bool {
	t, ok := a.(*cardtext.TriggeredDef)
	return ok && t.Ability.Chapter() > 0
}

// CeaseWaiting has those waiting to be put on the stack cease to exist, as an effect ends the combat phase (725.2a).
// Unlike [Abilities.ForgetBetween], a delayed one among them has triggered, and doesn't wait again.
func (ta *Abilities) CeaseWaiting() { ta.pending = slices.Delete(ta.pending, 0, len(ta.pending)) }

// ForgetBetween forgets those that triggered after from of them waited and until to of them did, keeping the later ones, as the game reverses an action that turns out
// illegal, or one part of it and not another (601.2e, 734.1). The last to have triggered are no longer counted, and the delayed ones among those forgotten haven't triggered, so they wait again (603.7b):
// a reversed action leaves no trace.
func (ta *Abilities) ForgetBetween(w *world.State, from, to int) {
	if to == len(ta.pending) {
		ta.triggerings -= to - from
	}
	for _, t := range ta.pending[from:to] {
		if t.usedUp != nil {
			ta.awaitAgain(*t.usedUp)
		}
		if t.limited != (cardtext.AbilityKey{}) {
			w.Objects.UnmarkUsed(t.Source, t.limited, w.Turn.Number()) // 734.1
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
func (ta *Abilities) PutTriggersOnStack(w *world.State, g Asks, order []model.PlayerID) (put bool) {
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
			ta.putTrigger(w, g, t, p)
			put = true
		}
	}
	// 800.4a: an ability its controller would control after leaving the game ceases to exist.
	ta.pending = slices.DeleteFunc(ta.pending, func(t pendingTrigger) bool { return !w.InGame(t.controller) })
	return put
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its modes, if it is modal (603.3c), then their targets (603.3d);
// an ability for which no mode is chosen, or for which there is no legal choice, is removed from the stack instead.
func (ta *Abilities) putTrigger(w *world.State, g Asks, t pendingTrigger, controller model.PlayerID) {
	id := g.PutAbility(t.Source, t.ability, controller)
	w.Objects.SetTriggered(id, t.triggering, t.at, xAsEntered(w, t))
	if t.remembered != (cardtext.AbilityKey{}) {
		w.Objects.SetSourceAbility(id, objects.NewSourceAbility(t.Source, t.remembered))
	}
	if t.Ability == noAbilityIndex {
		w.Objects.SetSourceTurnedOver(id, t.turnedOverAtCreation) // 701.27g: since it was created, not since it was put on the stack
	}
	if !g.AnnounceAsPut(id, t.ability.Announcement(t.triggering), controller) {
		g.RemoveObject(id) // 603.3c-d
	}
}

// xAsEntered returns X for a triggered ability that triggered as its source entered: the value announced for the spell that became it (107.3m); 0 for any other.
func xAsEntered(w *world.State, t pendingTrigger) int {
	if t.triggering == nil {
		return 0
	}
	for _, e := range t.triggering.Causes() {
		if e, ok := e.(model.EnteredZone); ok && e.Object == t.Source && e.To == model.ZoneBattlefield && e.From == model.ZoneStack {
			return w.Objects.Object(e.Was).Cast().X
		}
	}
	return 0
}

// TriggerReflexive has the reflexive triggered ability of the source, controlled by you, wait to be put on the stack, if it triggered (603.12).
func (ta *Abilities) TriggerReflexive(w *world.State, g Asks, source model.ObjectID, you model.PlayerID, reflexive model.ReflexiveTriggering) {
	t, ok := reflexive.Triggering()
	if !ok {
		return
	}
	ta.checkTriggering(w, g, source, t)
	triggered := pendingTrigger{
		Source: source, Ability: noAbilityIndex, Condition: reflexive.String(), triggering: t,
		controller: you, ability: cardtext.NoAbility{}, turnedOverAtCreation: w.Objects.Object(source).TurnedOver(),
	}
	ta.number(w, &triggered)
	ta.pending = append(ta.pending, triggered)
}

// CreateDelayed creates the delayed triggered ability (603.7a): events that happened before it was created don't trigger it, as it is checked only against the batches that close later.
func (ta *Abilities) CreateDelayed(w *world.State, g Asks, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(w, g, delayedTriggeredAbility{source: source, controller: controller, ability: a})
}

// CreateDelayedThisTurn is [Abilities.CreateDelayed] for an ability with the stated duration "this turn" (603.7b): it triggers each time, until [Abilities.EndThisTurnAbilities].
func (ta *Abilities) CreateDelayedThisTurn(w *world.State, g Asks, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(w, g, delayedTriggeredAbility{source: source, controller: controller, ability: a, lasts: durationThisTurn})
}

// CreateDelayedThisCombat is [Abilities.CreateDelayedThisTurn] for the stated duration "this combat", until [Abilities.EndThisCombatAbilities].
func (ta *Abilities) CreateDelayedThisCombat(w *world.State, g Asks, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(w, g, delayedTriggeredAbility{source: source, controller: controller, ability: a, lasts: durationThisCombat})
}

// CreateDelayedUntilNextTurn is [Abilities.CreateDelayedThisTurn] for the stated duration "until your next turn", until [Abilities.EndUntilNextTurnAbilities] for its controller.
func (ta *Abilities) CreateDelayedUntilNextTurn(w *world.State, g Asks, source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	ta.createDelayed(w, g, delayedTriggeredAbility{source: source, controller: controller, ability: a, lasts: durationUntilNextTurn})
}

func (ta *Abilities) createDelayed(w *world.State, g Asks, d delayedTriggeredAbility) {
	if !ta.checkDelayed(w, g, d.source, d.ability) {
		return
	}
	ta.created++
	d.turnedOverAtCreation, d.place = w.Objects.Object(d.source).TurnedOver(), ta.created
	ta.delayed = append(ta.delayed, d)
}

// checkDelayed reports whether the delayed triggered ability the source creates as it resolves is one, which no catalog could check, and the game creates it only if it is (603.7),
// checked or not; if the game checks cards (engine's Checks.Cards), it tells why one isn't.
func (*Abilities) checkDelayed(w *world.State, g Asks, source model.ObjectID, a model.TriggeredAbility) bool {
	err := a.Check()
	if err == nil && a.IsStateTrigger() {
		err = errors.New("a state trigger, which the engine checks on objects' abilities alone") // 603.8
	}
	if err == nil && a.IsTriggeredOnceEachTurn() {
		err = errors.New("once each turn, which the engine limits on objects' abilities alone")
	}
	if err == nil && a.RemembersEarlierUses() {
		err = errors.New("what it remembers of earlier, which the engine keeps of objects' abilities alone")
	}
	if err != nil && g.ChecksCards() {
		w.Checks.Report(fmt.Errorf("creating a delayed triggered ability of %s: %w", w.Name(source), err))
	}
	return err == nil
}

// EndThisTurnAbilities ends the delayed triggered abilities that last this turn (514.2).
func (ta *Abilities) EndThisTurnAbilities() {
	ta.delayed = slices.DeleteFunc(ta.delayed, func(d delayedTriggeredAbility) bool { return d.lasts == durationThisTurn })
}

// EndThisCombatAbilities ends the delayed triggered abilities that last this combat, as the combat phase ends (511.3).
func (ta *Abilities) EndThisCombatAbilities() {
	ta.delayed = slices.DeleteFunc(ta.delayed, func(d delayedTriggeredAbility) bool { return d.lasts == durationThisCombat })
}

// EndUntilNextTurnAbilities ends the delayed triggered abilities that last until the next turn of player p, as it begins (611.2a). Those of a player
// who has left the game need no ending: none is put on the stack (800.4d).
func (ta *Abilities) EndUntilNextTurnAbilities(p model.PlayerID) {
	ta.delayed = slices.DeleteFunc(ta.delayed, func(d delayedTriggeredAbility) bool { return d.lasts == durationUntilNextTurn && d.controller == p })
}

// checkTriggering tells, if the game checks cards (engine's Checks.Cards), why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (*Abilities) checkTriggering(w *world.State, g Asks, source model.ObjectID, t *model.Triggering) {
	if !g.ChecksCards() {
		return
	}
	if err := t.Check(); err != nil {
		w.Checks.Report(fmt.Errorf("checking a triggered ability of %s: %w", w.Name(source), err))
	}
}

// CollectTriggered has the triggered abilities the events trigger wait to be put on the stack (603.3), read of the game as it is at this call:
// after the batch of events, or, for players losing the game, before they leave it (603.10f). It forgets what [Abilities.LookBackAtPermanents] read.
func (ta *Abilities) CollectTriggered(w *world.State, g Asks, events []model.Event) {
	ta.pending = append(ta.pending, ta.triggered(w, g, events)...)
	ta.lookBack = lookBack{}
}

// triggered returns the triggered abilities the events given trigger, which just happened or, for players losing the game, are about to, in the order the events happened, then by source.
// The sources checked are the objects that exist immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, or before players leave the game (603.10f), so each source's controller and abilities, and the state its trigger condition reads,
// are those of that moment, but for what permanents see as players leave ([Abilities.LookBackAtPermanents]).
func (ta *Abilities) triggered(w *world.State, g Asks, events []model.Event) []pendingTrigger {
	if len(events) == 0 {
		return nil
	}
	b := batch{events: events, kinds: model.KindsOf(events...)}
	found := ta.triggeredBySources(w, g, &b)
	found = append(found, ta.triggerDelayed(w, g, &b)...)
	found = append(found, ta.triggerSourceless(w, g, &b)...)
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
		ta.number(w, &triggered[i])
	}
	return triggered
}

// triggeredBySources returns the triggerings on the batch of the abilities of the objects that exist, not the delayed ones,
// by source then ability: those that can trigger on its kinds of events and function where the source is (113.6). They have yet to be numbered ([Abilities.number]).
func (ta *Abilities) triggeredBySources(w *world.State, g Asks, b *batch) []foundTrigger {
	var found []foundTrigger
	more := additional{w: w, events: b.events}
	for _, s := range ta.lookBack.split(b, possibleSources(w, b)) {
		for i, ab := range s.abilities(w) {
			a, ok := ab.Def.(*cardtext.TriggeredDef)
			if !ok || !a.Zones.Has(s.zone) || a.Ability.Kinds()&b.kinds == 0 { // 113.6
				continue
			}
			ability := a.Ability
			if _, ok := ability.ReplicateCost(); ok {
				cast := w.Objects.Object(s.id).Cast()
				times := cast.ReplicatePaid(ab.Key)
				if times == 0 {
					continue // the "if" of 702.56a
				}
				paid := ability.Replicating(times) // for the payments made for this instance alone (702.56b)
				ability = &paid
			}
			once := a.Ability.IsTriggeredOnceEachTurn()
			if once && w.Objects.UsedIn(s.id, ab.Key, w.Turn.Number()) {
				continue
			}
			t := pendingTrigger{Source: s.id, Ability: i, controller: s.controller(w), ability: a}
			if a.Ability.IsDoneOnceEachTurn() && w.Objects.DoneIn(objects.NewSourceAbility(s.id, ab.Key), t.controller, w.Turn.Number()) {
				continue // 603.2h
			}
			if a.Ability.RemembersEarlierUses() {
				t.remembered = ab.Key
			}
			triggered := ta.triggers(w, g, b, s, t, ability)
			if s.zone == model.ZoneBattlefield { // only the abilities of permanents trigger additional times (603.2d)
				triggered = more.add(triggered)
			}
			if once && len(triggered) > 0 {
				triggered = onlyOnce(w, triggered, ab.Key)
			}
			found = append(found, triggered...)
		}
	}
	return found
}

// onlyOnce returns the first of the triggerings of an ability that triggers only once each turn, which has then triggered: the others are not triggered, those
// that would be additional ones (603.2d) included.
func onlyOnce(w *world.State, triggered []foundTrigger, k cardtext.AbilityKey) []foundTrigger {
	w.Objects.MarkUsed(triggered[0].Source, k, w.Turn.Number())
	first := triggered[0]
	first.limited = k
	return []foundTrigger{first}
}

// number gives the triggering its ID, which tells it from the others (603.2c), and notes when it triggered.
func (ta *Abilities) number(w *world.State, t *pendingTrigger) {
	ta.triggerings++
	t.ID, t.at = ta.triggerings, w.Layers.Latest()
}

// triggers returns the ability of a card, a, once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (ta *Abilities) triggers(w *world.State, g Asks, b *batch, s possibleSource, t pendingTrigger, a *model.TriggeredAbility) []foundTrigger {
	if s.entered && s.left {
		return nil // it was in its zone neither immediately before nor immediately after the batch
	}
	return ta.triggersOn(w, g, t, *a, b.seenBy(s))
}

// triggersOn returns the triggerings of the ability on the events its source sees, in the order of their first events, with the condition of the intervening "if" clause holding (603.4).
// t is the pending trigger each one is, but for what it determined.
func (ta *Abilities) triggersOn(w *world.State, g Asks, t pendingTrigger, a model.TriggeredAbility, seen model.Batch) []foundTrigger {
	v := w.View(t.Source, t.controller)
	triggerings := a.Triggers(v, seen)
	var found []foundTrigger
	for i := range triggerings {
		if triggerings[i].If(v) {
			t.triggering = &triggerings[i]
			ta.checkTriggering(w, g, t.Source, t.triggering)
			t.Condition = a.String()
			found = append(found, foundTrigger{t, t.triggering.First()})
		}
	}
	return found
}

// triggerDelayed returns the delayed triggered abilities the batch triggers, each at its first triggering only, which it then forgets, but for one with a stated duration (603.7b).
func (ta *Abilities) triggerDelayed(w *world.State, g Asks, b *batch) []foundTrigger {
	var found []foundTrigger
	remaining := ta.delayed[:0]
	for _, d := range ta.delayed {
		if d.ability.Kinds()&b.kinds == 0 {
			remaining = append(remaining, d)
			continue
		}
		triggered := ta.triggersOn(w, g, d.pending(), d.ability, model.Batch{Events: b.events})
		switch {
		case d.lasts != durationUntilItTriggers: // 603.7b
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
func (ta *Abilities) triggerSourceless(w *world.State, g Asks, b *batch) []foundTrigger {
	controller, abilities := g.MonarchAbilities()
	var found []foundTrigger
	for _, a := range abilities {
		if a.Kinds()&b.kinds == 0 {
			continue
		}
		t := pendingTrigger{Source: 0, Ability: noAbilityIndex, controller: controller, ability: cardtext.NoAbility{}}
		found = append(found, ta.triggersOn(w, g, t, a, model.Batch{Events: b.events})...)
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
func possibleSources(w *world.State, b *batch) []possibleSource {
	var sources []possibleSource
	entered := w.Objects.IDs() // the first object that entered a zone in the batch: the later ones did too
	for _, e := range b.events {
		switch e := e.(type) { //nolint:gochecksumtype // only the zone changes tell which objects may trigger
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			var granted model.EventKinds
			if e.From == model.ZoneBattlefield {
				granted = lastKnownTriggerKinds(w, e.Object)
			}
			if mayTrigger(w, e.Object, b.kinds, granted) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		default: // the other events move no object
		}
	}
	granted := w.Layers.Summary(w).GrantedTriggers
	for _, z := range [...]model.Zone{model.ZoneBattlefield, model.ZoneGraveyard, model.ZoneStack, model.ZoneExile, model.ZoneCommand} {
		kinds := w.Objects.TriggerKinds(z) // what the abilities of the game's cards that function in the zone can trigger on (113.6)
		if z == model.ZoneBattlefield || z == model.ZoneStack {
			kinds |= granted
		}
		if kinds&b.kinds == 0 {
			continue
		}
		owners := model.PlayerID(1) // any owner stands for all in a zone all players share
		if objects.ListedByOwner(z) {
			owners = w.Count()
		}
		for p := range owners {
			for _, id := range w.Objects.Listed(z, p) {
				if mayTrigger(w, id, b.kinds, granted) {
					sources = append(sources, possibleSource{id: id, zone: z})
				}
			}
		}
	}
	for i := range sources {
		sources[i].entered = sources[i].id >= entered
	}
	slices.SortFunc(sources, bySource)
	if w.Checks.Sampled(&w.Checks.Sources) {
		recomputeSources(w, b, sources)
	}
	return sources
}

// mayTrigger reports whether the object may have a triggered ability that functions in the zone it is in, or last was in, and can trigger on the kinds of events:
// one noted for its card ([objects.Table.CardTriggers]: printed, that of a copy, or granted to it in exile), or, for a permanent or a spell, one an effect may grant it (613.1f), of the granted kinds. A permanent that left the battlefield was last there,
// so a granted "dies" ability counts.
func mayTrigger(w *world.State, id model.ObjectID, kinds, granted model.EventKinds) bool {
	zone := w.Zone(id)
	zones, printed := w.Objects.CardTriggers(id) // where the abilities of its card function (113.6), and what they can trigger on
	return printed&kinds != 0 && zones.Has(zone) || (zone == model.ZoneBattlefield || zone == model.ZoneStack) && granted&kinds != 0
}

// lastKnownTriggerKinds returns the kinds of events the triggered abilities the permanent had as it left the battlefield can trigger on, granted ones included (603.10a, 608.2h):
// what it had immediately before the event, but for what another move of the same event had already taken from it (zonechange.takeOut).
//
// TODO(#155): that is a known gap, not intended behavior: when two permanents leave together and one grants the other a "dies" ability, the grantee can lose it to the earlier move before its own
// last known information is taken (603.10a).
func lastKnownTriggerKinds(w *world.State, id model.ObjectID) model.EventKinds {
	var kinds model.EventKinds
	if c := w.Objects.Object(id).LastKnown; c != nil { // nil for an object that hasn't left its zone
		for _, ab := range c.Abilities {
			if a, ok := ab.Def.(*cardtext.TriggeredDef); ok {
				kinds |= a.Ability.Kinds()
			}
		}
	}
	return kinds
}

// recomputeSources compares the possible sources of a batch's triggered abilities, which [possibleSources] looks for among the permanents only where the catalog
// or the summary counts an ability on the batch's kinds of events, with every permanent that has one functioning on the battlefield, as the layers give them (603.2, 613.1f):
// a static ability that grants a triggered ability the catalog doesn't count ([cardtext.Face].GrantsTriggers) leaves a permanent out.
func recomputeSources(w *world.State, b *batch, sources []possibleSource) {
	for _, r := range w.Layers.Table(w, nil) { // the characteristics of each permanent (613), and of each emblem
		if r.State.Zone != model.ZoneBattlefield || slices.ContainsFunc(sources, func(s possibleSource) bool { return s.id == r.ID }) {
			continue
		}
		for _, ab := range r.Characteristics.Abilities {
			if a, ok := ab.Def.(*cardtext.TriggeredDef); ok && a.Zones.Has(model.ZoneBattlefield) && a.Ability.Kinds()&b.kinds != 0 {
				w.Checks.Report(fmt.Errorf("%w: possible sources: object %d (%s) has a triggered ability on what is checked and isn't one", layers.ErrRecomputed, r.ID, r.Characteristics.Name))
				return
			}
		}
	}
}
