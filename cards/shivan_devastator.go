package cards

import "mtg-engine/model"

func shivanDevastator() *model.OracleCard {
	return creatureCard(face("Shivan Devastator", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordHaste),
		Abilities: []model.Ability{
			model.EntersWithXCounters("This creature enters with X +1/+1 counters on it.", model.CounterKindPlusOnePlusOne),
		},
	}))
}
