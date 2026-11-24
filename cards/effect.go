package cards

import "mtg-engine/model"

// What several cards do, to be embedded by an ability beside its trigger condition.

// proliferates is the effect "proliferate" (701.34a), whatever the trigger event determined.
type proliferates[T any] struct{}

// Resolve is the effect.
func (proliferates[T]) Resolve(ctx model.Ctx, _ T) { ctx.Proliferate() }
