package cards

import "mtg-engine/model"

func everflowingChalice() *model.OracleCard {
	const enters = "This artifact enters with a charge counter on it for each time it was kicked."
	return model.Permanent(face("Everflowing Chalice", model.CopiableValues{
		OptionalCosts: []model.OptionalCost{model.Multikicker(cost(2))},
		Abilities: []model.Ability{
			model.EntersWithKickerCounters(enters, model.CounterKindCharge),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1}, Amount: countersOnSource(model.CounterKindCharge)},
		},
	}))
}
