package cards

import "mtg-engine/model"

func crawGiant() *model.OracleCard {
	return creatureCard(face("Craw Giant", model.CopiableValues{
		Keywords:  keywords(model.KeywordTrample),
		Abilities: []model.Ability{model.Rampage(2).Paragraph(2)},
	}))
}
