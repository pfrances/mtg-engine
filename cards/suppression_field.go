package cards

import "mtg-engine/model"

// TODO(#158): "unless they're mana abilities" becomes a filter once an effect changes the cost of a mana ability; until then no rule can observe it,
// as the engine asks the activation cost effects of the activated abilities that aren't mana abilities only.
func suppressionField() *model.OracleCard {
	return model.Permanent(face("Suppression Field", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}}}}},
		},
	}))
}
