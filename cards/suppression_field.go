package cards

import "mtg-engine/model"

// Activated abilities cost {2} more to activate unless they're mana abilities.
// TODO(#158): "unless they're mana abilities" becomes a filter once a mana ability can have a mana cost; until then no rule can observe it,
// as the engine asks the activation cost effects of the activated abilities that aren't mana abilities only.
func suppressionField() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Suppression Field", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}}}}},
		},
	})), "the tax on abilities activated from another zone than the battlefield, such as cycling (#175)")
}
