package cards

import "mtg-engine/model"

func rapaciousDragon() *model.OracleCard {
	return creatureCard(face("Rapacious Dragon", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(createTwoTreasures)).Paragraph(2),
		},
	}))
}
