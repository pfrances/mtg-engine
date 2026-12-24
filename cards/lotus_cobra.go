package cards

import "mtg-engine/model"

func lotusCobra() *model.OracleCard {
	return creatureCard(face("Lotus Cobra", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(addOneManaOfAnyColor)).Paragraph(1),
		},
	}))
}
