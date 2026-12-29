package cards

import "mtg-engine/model"

func thrabenWatcher() *model.OracleCard {
	return creatureCard(face("Thraben Watcher", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{getsPlusOnePlusOneAndHas(another(nontoken(creatureYouControl())), model.KeywordVigilance)},
	}))
}
