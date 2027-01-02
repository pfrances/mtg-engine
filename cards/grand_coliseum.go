package cards

import "mtg-engine/model"

func grandColiseum() *model.OracleCard {
	return model.Permanent(face("Grand Coliseum", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Damage: 1},
		},
	}))
}
