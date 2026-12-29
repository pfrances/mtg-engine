package cards

import "mtg-engine/model"

func elementalBond() *model.OracleCard {
	return model.Permanent(face("Elemental Bond", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(withPowerAtLeast(creatureYouControl(), 3))), model.Do(drawACard)).Paragraph(1),
		},
	}))
}
