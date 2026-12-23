package triggering

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Triggered is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type Triggered struct {
	Source  model.ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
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

// noAbilityIndex is the index of the ability of a triggered ability that isn't one of the abilities of its source: a reflexive (603.12) or a delayed (603.7) one.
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
}

// seenBy returns the events the source sees: all of them if it is in its zone immediately before and after the batch,
// or else those that are looked back on if it left (603.10), or the others if it entered (603.10).
func (b *batch) seenBy(s possibleSource) model.Batch {
	if !s.entered && !s.left {
		return model.Batch{Events: b.events}
	}
	if b.hiddenAhead == nil {
		b.hiddenAhead, b.hiddenBack = make([]bool, len(b.events)), make([]bool, len(b.events))
		for i, e := range b.events {
			b.hiddenAhead[i] = looksBack(e)
			b.hiddenBack[i] = !b.hiddenAhead[i]
		}
	}
	if s.left {
		return model.Batch{Events: b.events, Hidden: b.hiddenBack}
	}
	return model.Batch{Events: b.events, Hidden: b.hiddenAhead}
}

// possibleSource is an object with a triggered ability functioning in the zone it was in immediately before or immediately after the batch of events.
type possibleSource struct {
	id   model.ObjectID
	zone model.Zone // the zone it is in, or was in as it left
	// entered and left report whether it entered or left its zone in the batch.
	entered, left bool
}

// looksBack reports whether the abilities that trigger on the event look back in time (603.10): a player losing the game (603.10f), or an object leaving a zone
// it is looked back on from ([leftLooksBack]).
//
// TODO(#447): only a source that leaves with the player is looked back on; one that stays is read after the effects giving the player control have ended.
func looksBack(e model.Event) bool {
	switch e := e.(type) { //nolint:gochecksumtype // the other events are looked back on by no ability
	case model.LeftZone:
		return leftLooksBack(e)
	case model.PlayerLost:
		return true
	default:
		return false
	}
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

// delayedTriggeredAbility is a delayed triggered ability (603.7) that was created and hasn't triggered yet, with what it was as it was created:
// its source and its controller, the player who controlled what created it as it resolved (603.7d-e). It is not an ability of any object.
type delayedTriggeredAbility struct {
	source     model.ObjectID
	controller model.PlayerID
	ability    model.TriggeredAbility
	// turnedOverAtCreation is the number of times its source had transformed when it was created (701.27g).
	turnedOverAtCreation int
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
	w.TriggeredAbility(&d.ability)
}
