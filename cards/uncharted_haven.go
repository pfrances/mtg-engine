package cards

import "mtg-engine/model"

func unchartedHaven() *model.OracleCard {
	return model.Permanent(face("Uncharted Haven", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.ChooseColorAsEnters("As it enters, choose a color."),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindChosenColor},
		},
	}))
}
