package cards

import "mtg-engine/model"

func heraldOfEternalDawn() *model.OracleCard {
	return creatureCard(face("Herald of Eternal Dawn", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlash, model.KeywordFlying),
		Abilities: []model.Ability{youCantLoseAndOpponentsCantWin()},
	}))
}
