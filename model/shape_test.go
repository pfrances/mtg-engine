package model_test

import "mtg-engine/model"

// shape is what an activated ability says of itself besides its effect.
type shape struct {
	cost    model.Cost
	keyword model.Keyword
	sorcery bool
	loyalty bool
}

func shapeOf(a model.ActivatedAbility) shape {
	return shape{cost: a.Cost, keyword: a.Keyword, sorcery: a.SorcerySpeed, loyalty: a.Loyalty}
}
