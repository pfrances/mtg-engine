package cards

import "mtg-engine/model"

func platinumAngel() *model.OracleCard {
	return creatureCard(face("Platinum Angel", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{youCantLoseAndOpponentsCantWin()},
	}))
}
