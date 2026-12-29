package cards

import "mtg-engine/model"

func alwaysWatching() *model.OracleCard {
	return model.Permanent(face("Always Watching", model.CopiableValues{
		Abilities: []model.Ability{getsPlusOnePlusOneAndHas(nontoken(creatureYouControl()), model.KeywordVigilance)},
	}))
}
