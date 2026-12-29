package cards

import "mtg-engine/model"

func graveTitan() *model.OracleCard {
	raiseTwo := model.Do(createTwoZombies)
	return creatureCard(face("Grave Titan", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), raiseTwo).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), raiseTwo).Paragraph(2),
		},
	}))
}
