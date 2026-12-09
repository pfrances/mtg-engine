package cards

import "mtg-engine/model"

// Activated abilities cost {2} more to activate unless they're mana abilities.
// An ability that functions in another zone, as cycling does, isn't taxed yet (#175).
// TODO(#158): "unless they're mana abilities" becomes a filter once a mana ability can have a mana cost; until then no rule can observe it,
// as the engine asks the activation cost effects of the activated abilities that aren't mana abilities only.
func suppressionField() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Suppression Field", ManaCost: cost(1, white), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "Activated abilities cost {2} more to activate unless they're mana abilities.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}}}}},
		},
	})
}
