package cards

import "mtg-engine/model"

func galacticWayfarer() *model.OracleCard {
	return model.Permanent(face("Galactic Wayfarer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(createLander)).Paragraph(1),
		},
	}))
}
