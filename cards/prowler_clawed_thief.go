package cards

import "mtg-engine/model"

func prowlerClawedThief() *model.OracleCard {
	return creatureCard(face("Prowler, Clawed Thief", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(youControl(villain())))), model.Do(thisConnives)).Paragraph(2),
		},
	}))
}
