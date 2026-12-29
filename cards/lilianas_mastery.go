package cards

import "mtg-engine/model"

func lilianasMastery() *model.OracleCard {
	return model.Permanent(face("Liliana's Mastery", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(youControl(zombie())),
			model.Whenever(model.Enters(model.This()), model.Do(createTwoZombies)).Paragraph(2),
		},
	}))
}
