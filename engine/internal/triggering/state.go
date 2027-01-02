package triggering

import (
	"slices"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// CollectStateTriggers has each state trigger whose state the game is in wait to be put on the stack (603.8), unless it has triggered and not yet left the stack.
// It looks for them as for the abilities a batch with no event triggers.
func (ta *Abilities) CollectStateTriggers(w *world.State, g Asks) {
	b := batch{kinds: model.EventKindState}
	var triggered []pendingTrigger // not yet waiting, so that the additional ones of one triggering (603.2d) don't stop each other
	for _, f := range ta.triggeredBySources(w, g, &b) {
		if ta.yetToLeaveStack(w, f.Source, f.ability) {
			continue
		}
		ta.number(w, &f.pendingTrigger)
		triggered = append(triggered, f.pendingTrigger)
	}
	ta.pending = append(ta.pending, triggered...)
}

// yetToLeaveStack reports whether the source's ability has triggered and not yet left the stack, waiting to be put on it or on it (603.8). Nothing keeps it: the triggered
// abilities waiting and the stack tell it, however the ability leaves. One waiting for a player who has left the game ceases to exist (800.4a), and doesn't count.
// An ability is told from the others of its source by what it does, so two instances of one ability (113.2c) would count as one, which no card gives an object.
func (ta *Abilities) yetToLeaveStack(w *world.State, source model.ObjectID, a objects.OnStack) bool {
	isIt := func(of model.ObjectID, ability objects.OnStack) bool { return of == source && ability == a }
	return slices.ContainsFunc(ta.pending, func(t pendingTrigger) bool { return w.InGame(t.controller) && isIt(t.Source, t.ability) }) ||
		slices.ContainsFunc(w.Objects.Stack(), func(id model.ObjectID) bool { o := w.Objects.Object(id); return isIt(o.Source, o.Ability()) })
}
