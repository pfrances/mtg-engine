package cards

import "mtg-engine/model"

func clifftopLookout() *model.OracleCard {
	return creatureCard(face("Clifftop Lookout", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(putTheFirstLandRevealedOntoTheBattlefield)).Paragraph(2),
		},
	}))
}
