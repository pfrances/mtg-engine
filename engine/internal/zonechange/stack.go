package zonechange

import (
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// ExileStack exiles every object on the stack, the one resolving included (725.2b): the cards and copies move, and an ability, which can't be exiled, ceases to exist.
func ExileStack(w *world.State, g Asks) {
	MoveOrCease(w, g, slices.Clone(w.Objects.Stack()), model.ZoneExile, func(model.ObjectID) bool { return true })
}
