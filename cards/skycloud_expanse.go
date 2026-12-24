package cards

import "mtg-engine/model"

func skycloudExpanse() *model.OracleCard {
	return model.Permanent(face("Skycloud Expanse", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{
				Cost: model.Cost{Mana: cost(1), Tap: true},
				Kind: model.ManaAbilityKindFixed,
				Mana: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1},
			},
		},
	}))
}
