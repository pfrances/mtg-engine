package cards

import "mtg-engine/model"

func memorialToFolly() *model.OracleCard {
	return model.Permanent(face("Memorial to Folly", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(black)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, black), Tap: true, SacrificeSelf: true},
				Effect: returnACreatureCardFromYourGraveyard(),
			},
		},
	}))
}
