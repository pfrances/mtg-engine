package engine

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type TriggeredAbility struct {
	Source  ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
	Ability int      // the index of the ability among the source's abilities as it triggered, static ones included
	// ID identifies this triggering in the game: an ability can trigger several times at once (603.2c), on different events.
	ID int
	// Condition is a short description of the trigger condition of an ability of a card of a [Catalog], for what chooses; empty if it has none.
	Condition string

	triggering *model.Triggering // what this triggering determined; nil for an ability the engine itself puts on the stack
}

// Causes returns the events that caused it to trigger (603.2d), which tell from each other the times an ability triggers at once; none for an ability the engine itself puts on the stack.
func (t TriggeredAbility) Causes() []model.Event {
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
	TriggeredAbility

	controller PlayerID
	// ability is what it is on the stack: its source's triggered ability, or [noAbility].
	ability onStack
}

// Triggered returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (g *Game) Triggered() []TriggeredAbility { return g.triggers.waiting() }

// chooseAnnounced has the player choose, among the options, the modes and targets of the triggered ability they put on the stack (603.3c-d);
// ok is false if no mode is chosen, or none can be.
func (g *Game) chooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	if len(o.Modes) == 0 || (!o.MoreThanOnce && len(o.Modes) < o.Least) {
		return nil, nil, false
	}
	most := o.Most
	if !o.MoreThanOnce {
		most = min(most, len(o.Modes))
	}
	chosen := []Option{{}}
	if len(o.Modes) > 1 || o.Least != 1 || most != 1 {
		c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseMode}, Least: o.Least, Most: most, MoreThanOnce: o.MoreThanOnce}
		for i, m := range o.Modes {
			c.Options = append(c.Options, Option{Kind: OptionKindText, Number: i, Text: m.Text})
		}
		chosen = g.choose(c)
	}
	slices.SortFunc(chosen, func(a, b Option) int { return cmp.Compare(a.Number, b.Number) }) // the order printed
	for _, m := range chosen {
		mode := o.Modes[m.Number]
		modes = append(modes, mode.Mode)
		for _, t := range mode.Targets {
			targets = append(targets, g.chooseTargets(id, t, mode.Text, p))
		}
	}
	return modes, targets, len(modes) > 0
}

// chooseTargets has the player choose the targets for an instance of the word "target" of the triggered ability they put on the stack, in the mode with the text.
func (g *Game) chooseTargets(id ObjectID, t TargetOptions, text string, p PlayerID) []Target {
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionTarget}, Text: text, Least: t.Least, Most: min(t.Most, len(t.Candidates))}
	for _, candidate := range t.Candidates {
		c.Options = append(c.Options, choosing.TargetOption(candidate))
	}
	var targets []Target
	for _, o := range g.choose(c) {
		targets = append(targets, choosing.TargetOf(o))
	}
	return targets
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
// or else those that are looked back on if it left (603.10a), or the others if it entered (603.10).
func (b *batch) seenBy(s possibleSource) model.Batch {
	if !s.entered && !s.left {
		return model.Batch{Events: b.events}
	}
	if b.hiddenAhead == nil {
		b.hiddenAhead, b.hiddenBack = make([]bool, len(b.events)), make([]bool, len(b.events))
		for i, e := range b.events {
			left, ok := e.(model.LeftZone)
			b.hiddenAhead[i] = ok && looksBack(left)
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
	id   ObjectID
	zone zone // the zone it is in, or was in as it left
	// entered and left report whether it entered or left its zone in the batch.
	entered, left bool
}

// looksBack reports whether the abilities that trigger on the object leaving its zone look back in time (603.10a): it left the battlefield or a graveyard,
// or was put into a hand or library from a zone whose objects all players can see (400.2).
func looksBack(e model.LeftZone) bool {
	switch e.From {
	case zoneBattlefield, zoneGraveyard:
		return true
	case zoneStack, zoneExile, zoneCommand:
		return e.To == zoneHand || e.To == zoneLibrary
	case zoneLibrary, zoneHand:
		return false
	default:
		return false
	}
}

// delayedTriggeredAbility is a delayed triggered ability (603.7) that was created and hasn't triggered yet, with what it was as it was created:
// its source and its controller, the player who controlled what created it as it resolved (603.7d-e). It is not an ability of any object.
type delayedTriggeredAbility struct {
	source     ObjectID
	controller PlayerID
	ability    model.TriggeredAbility
}

// pending returns what the delayed triggered ability is as it triggers: an ability of no object ([noAbility]), controlled by the player who controlled what created it.
func (d delayedTriggeredAbility) pending() pendingTrigger {
	return pendingTrigger{Source: d.source, Ability: noAbilityIndex, controller: d.controller, ability: noAbility{}}
}
