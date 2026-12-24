package cards

import "mtg-engine/model"

func theBeaconOfKahless() *model.OracleCard {
	return model.Permanent(face("The Beacon of Kahless", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: func(v model.View) int { return v.PlayersAttackedThisTurn(v.You()) }},
		},
	}))
}
