package cards

import "mtg-engine/model"

func benalishCavalry() *model.OracleCard {
	return creatureCard(face("Benalish Cavalry", model.CopiableValues{
		Abilities: []model.Ability{model.Flanking().Paragraph(1)},
	}))
}
