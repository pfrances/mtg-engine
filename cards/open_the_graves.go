package cards

import "mtg-engine/model"

func openTheGraves() *model.OracleCard {
	return model.Permanent(face("Open the Graves", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(nontoken(creatureYouControl()))), model.Do(createAZombie)).Paragraph(1),
		},
	}))
}
