package cards

import "mtg-engine/model"

func ferociousColonist() *model.OracleCard {
	return creatureCard(face("Ferocious Colonist", model.CopiableValues{
		Keywords:  keywords(model.KeywordDoubleStrike),
		Abilities: []model.Ability{model.Melee().Paragraph(2)},
	}))
}
