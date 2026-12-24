package cards

import "mtg-engine/model"

func eonHub() *model.OracleCard {
	return model.Permanent(face("Eon Hub", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{
				Effect: model.SkipStep("Players skip their upkeep steps.", model.APlayer(), model.StepUpkeep),
			}}}},
		},
	}))
}
