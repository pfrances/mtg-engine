package cards

import "mtg-engine/model"

func pestControl() *model.OracleCard {
	small := withManaValue(nonland(), model.AtMost(1))
	return model.Sorcery(face("Pest Control", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: destroyAll(small)},
			model.Cycling(model.Cost{Mana: cost(2)}),
		},
	}))
}
