package cards

import "mtg-engine/model"

func windbornMuse() *model.OracleCard {
	return creatureCard(face("Windborn Muse", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{unlessTheyPayTwo()},
	}))
}
