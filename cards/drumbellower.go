package cards

import "mtg-engine/model"

func drumbellower() *model.OracleCard {
	return model.Permanent(face("Drumbellower", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatureYouControl()},
				Mod:   model.UntapsInOtherUntapSteps{},
			}}}},
		},
	}))
}
