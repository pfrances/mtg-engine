package zonechange

import (
	"slices"

	"mtg-engine/model"
)

// exilingStack is what exiling every object on the stack asks.
type exilingStack interface {
	zonesMoving
	Stack() []model.ObjectID
}

// ExileStack exiles every object on the stack, the one resolving included (725.2b): the cards and copies move, and an ability, which can't be exiled, ceases to exist.
func ExileStack(g exilingStack) {
	MoveOrCease(g, slices.Clone(g.Stack()), model.ZoneExile, func(model.ObjectID) bool { return true })
}
