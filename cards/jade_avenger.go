package cards

import "mtg-engine/model"

func jadeAvenger() *model.OracleCard {
	return creatureCard(face("Jade Avenger", model.CopiableValues{
		Abilities: []model.Ability{model.Bushido(2).Paragraph(1)},
	}))
}
