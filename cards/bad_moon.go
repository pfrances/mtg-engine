package cards

import "mtg-engine/model"

func badMoon() *model.OracleCard {
	return model.Permanent(face("Bad Moon", model.CopiableValues{
		Abilities: []model.Ability{getsPlusOnePlusOne(blackCreature())},
	}))
}
