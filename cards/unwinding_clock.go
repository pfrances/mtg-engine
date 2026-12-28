package cards

import "mtg-engine/model"

func unwindingClock() *model.OracleCard {
	return model.Permanent(face("Unwinding Clock", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: youControl(artifact())},
				Mod:   model.UntapsInOtherUntapSteps{},
			}}}},
		},
	}))
}
