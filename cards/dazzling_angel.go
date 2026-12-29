package cards

import "mtg-engine/model"

func dazzlingAngel() *model.OracleCard {
	return creatureCard(face("Dazzling Angel", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(another(creatureYouControl()))), youGainLife(1)).Paragraph(2)},
	}))
}
