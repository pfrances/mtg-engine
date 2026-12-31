package cards

import "mtg-engine/model"

func garruksPackleader() *model.OracleCard {
	return creatureCard(face("Garruk's Packleader", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(withPowerAtLeast(creatureYouControl(), 3)))), model.Do(mayDrawACard)).Paragraph(1),
		},
	}))
}
