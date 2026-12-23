package triggering

import (
	"slices"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// stackReading is what telling whether a state-triggered ability is on the stack asks.
type stackReading interface {
	Stack() []model.ObjectID
	Source(id model.ObjectID) model.ObjectID   // the object whose ability it is (113.7); 0 for a spell
	Ability(id model.ObjectID) objects.OnStack // nil for a spell
}

// stateChecking is what checking the state triggers asks.
type stateChecking interface {
	collecting
	stackReading
	InGame(p model.PlayerID) bool
}

// CollectStateTriggers has each state trigger whose state the game is in wait to be put on the stack (603.8), unless it has triggered and not yet left the stack.
// It looks for them as for the abilities a batch with no event triggers.
func (ta *Abilities) CollectStateTriggers(g stateChecking) {
	b := batch{kinds: model.EventKindState}
	for _, f := range ta.triggeredBySources(g, &b) {
		if ta.yetToLeaveStack(g, f.Source, f.ability) {
			continue
		}
		ta.number(&f.pendingTrigger)
		ta.pending = append(ta.pending, f.pendingTrigger)
	}
}

// yetToLeaveStack reports whether the source's ability has triggered and not yet left the stack, waiting to be put on it or on it (603.8). Nothing keeps it: the triggered
// abilities waiting and the stack tell it, however the ability leaves. One waiting for a player who has left the game ceases to exist (800.4a), and doesn't count.
// An ability is told from the others of its source by what it does, so two instances of one ability (113.2c) would count as one, which no card gives an object.
func (ta *Abilities) yetToLeaveStack(g stateChecking, source model.ObjectID, a objects.OnStack) bool {
	isIt := func(of model.ObjectID, ability objects.OnStack) bool { return of == source && ability == a }
	return slices.ContainsFunc(ta.pending, func(t pendingTrigger) bool { return g.InGame(t.controller) && isIt(t.Source, t.ability) }) ||
		slices.ContainsFunc(g.Stack(), func(id model.ObjectID) bool { return isIt(g.Source(id), g.Ability(id)) })
}
