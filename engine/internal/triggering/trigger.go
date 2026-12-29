package triggering

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Triggered is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a), or,
// for an ability with no source, by the player who was the monarch then (726.2).
type Triggered struct {
	Source  model.ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a); 0 for an ability with no source (726.2)
	Ability int            // the index of the ability among the source's abilities as it triggered, static ones included
	// ID identifies this triggering in the game: an ability can trigger several times at once (603.2c), on different events.
	ID int
	// Condition is a short description of the trigger condition of an ability of a card of engine's Catalog, for what chooses; empty if it has none.
	Condition string

	triggering *model.Triggering // what this triggering determined; nil for an ability the engine itself puts on the stack
}

// Causes returns the events that caused it to trigger (603.2d), which tell from each other the times an ability triggers at once; none for a state trigger (603.8) or an ability the engine itself puts on the stack.
func (t Triggered) Causes() []model.Event {
	if t.triggering == nil {
		return nil
	}
	return t.triggering.Causes()
}

// noAbilityIndex is the index of the ability of a triggered ability that isn't one of the abilities of its source: a reflexive (603.12) or a delayed (603.7) one, or one with no source (726.2).
const noAbilityIndex = -1

// pendingTrigger is a triggered ability waiting to be put on the stack, with what it was as it triggered:
// the player who controlled its source then, who controls it (603.3a, 109.4b), and the ability of the source it is.
type pendingTrigger struct {
	Triggered

	controller model.PlayerID
	// ability is what it is on the stack: its source's triggered ability, or [cardtext.NoAbility].
	ability objects.OnStack
	// turnedOverAtCreation is, for a delayed or reflexive one ([noAbilityIndex]), the number of times its source had transformed when it was created (701.27g, 603.12).
	turnedOverAtCreation int
	// usedUp is the delayed triggered ability that triggered as this one, which waits again if the triggering is reversed (603.7b, 734.1); nil for any other.
	usedUp *delayedTriggeredAbility
}

// fingerprint writes the triggered ability waiting to be put on the stack, but not the ability it is, which its source's abilities tell.
func (p *pendingTrigger) fingerprint(w writer) {
	w.SeenBy(p.Source, p.controller)
	w.Num(int(p.Source))
	w.Num(p.Ability)
	w.Num(p.ID)
	w.Text(p.Condition)
	w.Triggering(p.triggering)
	w.Num(int(p.controller))
	w.Num(p.turnedOverAtCreation)
}

// foundTrigger is an ability that triggered, with the index in the batch of the first event that triggered it.
type foundTrigger struct {
	pendingTrigger

	event int
}

// batch is the events that happened at once, as each source sees them. Sources share what they see.
type batch struct {
	events []model.Event
	kinds  model.EventKinds
	// hiddenAhead are the events a source that entered its zone in the batch doesn't see, and hiddenBack those that one that left it doesn't; nil until a source needs them.
	hiddenAhead, hiddenBack []bool
	// hideCovered hides what a permanent sees as it was before players left, and hideUncovered all the rest ([lookBack.split]); nil if none left.
	hideCovered, hideUncovered []bool
	// hideExiled hides the exile of what the leaving players still controlled once their effects had ended; nil with the two above.
	hideExiled []bool
}

// seenBy returns the events the source sees. As players leave the game, a permanent sees what is looked back on as it was before they did, and the rest as it is (603.10a).
func (b *batch) seenBy(s possibleSource) model.Batch {
	switch {
	case s.before != nil:
		return model.Batch{Events: b.events, Hidden: b.hideUncovered}
	case s.readBefore:
		hidden := either(b.hiddenBy(s), b.hideCovered)
		if s.goneBeforeExile {
			hidden = either(hidden, b.hideExiled)
		}
		return model.Batch{Events: b.events, Hidden: hidden}
	default:
		return model.Batch{Events: b.events, Hidden: b.hiddenBy(s)}
	}
}

// hiddenBy returns the events the source doesn't see for the zone it is in: none if it is there immediately before and after the batch,
// or else all but those that are looked back on if it left (603.10), or those if it entered (603.10).
func (b *batch) hiddenBy(s possibleSource) []bool {
	if !s.entered && !s.left {
		return nil
	}
	if b.hiddenAhead == nil {
		b.hiddenAhead, b.hiddenBack = make([]bool, len(b.events)), make([]bool, len(b.events))
		for i, e := range b.events {
			b.hiddenAhead[i] = looksBack(e)
			b.hiddenBack[i] = !b.hiddenAhead[i]
		}
	}
	if s.left {
		return b.hiddenBack
	}
	return b.hiddenAhead
}

// either returns the events hidden by one or the other, of which the first may be nil, which hides none.
func either(hidden, others []bool) []bool {
	if hidden == nil {
		return others
	}
	both := slices.Clone(others)
	for i := range both {
		both[i] = both[i] || hidden[i]
	}
	return both
}

// possibleSource is an object with a triggered ability functioning in the zone it was in immediately before or immediately after the batch of events.
type possibleSource struct {
	id   model.ObjectID
	zone model.Zone // the zone it is in, or was in as it left
	// entered and left report whether it entered or left its zone in the batch.
	entered, left bool
	// readBefore reports whether it is also a source as it was before players left the game, and before is that reading of it ([lookBack.split]).
	readBefore bool
	before     *permanentBefore
	// goneBeforeExile reports whether it left its zone before what the leaving players still controlled was exiled (800.4a, "then").
	goneBeforeExile bool
}

// bySource orders the sources as they became objects.
func bySource(a, b possibleSource) int { return cmp.Compare(a.id, b.id) }

// abilities returns the abilities the source has.
func (s possibleSource) abilities(g sourceReading) []cardtext.Ability {
	if s.before != nil {
		return s.before.abilities
	}
	return g.Abilities(s.id)
}

// controller returns who controls the source (603.3a).
func (s possibleSource) controller(g sourceReading) model.PlayerID {
	if s.before != nil {
		return s.before.controller
	}
	return g.Controller(s.id)
}

// looksBack reports whether the abilities that trigger on the event of a batch look back in time (603.10): an object leaving a zone it is looked back on from
// ([leftLooksBack]), or a permanent sacrificed. A player losing the game is looked back on too (603.10f),
// but is recorded in no batch of the game's events: it is checked before they leave (leaving.LookBack).
func looksBack(e model.Event) bool {
	if left, ok := e.(model.LeftZone); ok {
		return leftLooksBack(left)
	}
	_, sacrificed := e.(model.Sacrificed) // it looks back as the permanent's leaving the battlefield does
	return sacrificed
}

// leftLooksBack reports whether the abilities that trigger on the object leaving its zone look back in time (603.10a): it left the battlefield or a graveyard,
// or was put into a hand or library from a zone whose objects all players can see (400.2).
func leftLooksBack(e model.LeftZone) bool {
	switch e.From {
	case model.ZoneBattlefield, model.ZoneGraveyard:
		return true
	case model.ZoneStack, model.ZoneExile, model.ZoneCommand:
		return e.To == model.ZoneHand || e.To == model.ZoneLibrary
	case model.ZoneLibrary, model.ZoneHand:
		return false
	default:
		return false
	}
}

// delayedTriggeredAbility is a delayed triggered ability (603.7) that was created and hasn't triggered yet, or lasts this turn, with what it was as it was created:
// its source and its controller, the player who controlled what created it as it resolved (603.7d-e). It is not an ability of any object.
type delayedTriggeredAbility struct {
	source     model.ObjectID
	controller model.PlayerID
	ability    model.TriggeredAbility
	// turnedOverAtCreation is the number of times its source had transformed when it was created (701.27g).
	turnedOverAtCreation int
	// place is greater than that of each delayed triggered ability created before it.
	place int
	// thisTurn reports whether it has the stated duration "this turn", so that triggering doesn't end it (603.7b).
	thisTurn bool
}

// pending returns what the delayed triggered ability is as it triggers: an ability of no object ([cardtext.NoAbility]), controlled by the player who controlled what created it.
func (d *delayedTriggeredAbility) pending() pendingTrigger {
	return pendingTrigger{
		Source: d.source, Ability: noAbilityIndex, controller: d.controller, ability: cardtext.NoAbility{},
		turnedOverAtCreation: d.turnedOverAtCreation,
	}
}

// fingerprint writes the delayed triggered ability.
func (d *delayedTriggeredAbility) fingerprint(w writer) {
	w.SeenBy(d.source, d.controller)
	w.Num(int(d.source))
	w.Num(int(d.controller))
	w.Num(d.turnedOverAtCreation)
	if d.thisTurn {
		w.Text("thisTurn")
	}
	w.TriggeredAbility(&d.ability)
}
