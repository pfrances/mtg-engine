package cards

import "mtg-engine/model"

func lyraDawnbringer() *model.OracleCard {
	return creatureCard(face("Lyra Dawnbringer", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying, model.KeywordFirstStrike, model.KeywordLifelink),
		Abilities: []model.Ability{getsPlusOnePlusOneAndHas(another(youControl(angel())), model.KeywordLifelink)},
	}))
}
