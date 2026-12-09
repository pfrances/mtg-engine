package cards

import "mtg-engine/model"

func trainingGrounds() *model.OracleCard {
	return model.Permanent(face("Training Grounds", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatureYouControl()},
				Mod:   model.ActivationCostEffect{CostChange: model.CostChange{Generic: -2, LeastMana: 1}},
			}}}},
		},
	}))
}
