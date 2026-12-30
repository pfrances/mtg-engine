package cards

import "mtg-engine/model"

func maro() *model.OracleCard {
	return creatureCard(face("Maro", model.CopiableValues{
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Hand(v.You(), model.ObjectFilter{})) }),
		},
	}))
}
