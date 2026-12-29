package cards

import "mtg-engine/model"

func gloriousAnthem() *model.OracleCard {
	return model.Permanent(face("Glorious Anthem", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(creatureYouControl()),
		},
	}))
}
