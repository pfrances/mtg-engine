package cards

import "mtg-engine/model"

// Activated abilities of creatures you control cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana.
func trainingGrounds() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Training Grounds", ManaCost: cost(0, blue), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "Activated abilities of creatures you control cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatureYouControl()},
				Mod:   model.ActivationCostEffect{CostChange: model.CostChange{Generic: -2, LeastMana: 1}},
			}}}},
		},
	})
}
