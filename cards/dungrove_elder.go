package cards

import "mtg-engine/model"

func dungroveElder() *model.OracleCard {
	return creatureCard(face("Dungrove Elder", model.CopiableValues{
		Keywords: keywords(model.KeywordHexproof),
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Permanents(youControl(landOfType("Forest")))) }),
		},
	}))
}
