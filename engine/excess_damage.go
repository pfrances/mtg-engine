package engine

import (
	"mtg-engine/engine/internal/damage"
	"mtg-engine/model"
)

// DamageWithExcess has the source deal the permanent what is lethal of n damage and excessTo the rest, in one damage event (120.4a).
func (r *resolution) DamageWithExcess(source model.ObjectID, n int, permanent model.ObjectID, excessTo model.Recipient) {
	if r.over || r.g.world.Objects.Permanent(permanent) == nil {
		return
	}
	r.DealDivided(source, damage.SplitExcess((*damagePort)(r.g), source, n, permanent, excessTo)...)
}
