package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// coinSides are the sides of a coin, in the order a call offers them (705.1).
var coinSides = []string{"heads", "tails"} //nolint:gochecknoglobals // a read-only list

func (r *resolution) FlipCoin() bool {
	call, called := choosing.First(r.choose(r.you, choices.Choice{Purpose: model.Purpose{Action: model.ActionCallCoinFlip}, Options: choosing.TextOptions(coinSides), Least: 1, Most: 1}))
	return called && call.Number == r.g.rng.IntN(len(coinSides)) // 705.2
}

func (r *resolution) AtRandom(ids ...model.ObjectID) (model.ObjectID, bool) {
	if r.over || len(ids) == 0 {
		return 0, false
	}
	return ids[r.g.rng.IntN(len(ids))], true
}
