package cards

import "mtg-engine/model"

func patchworkBanner() *model.OracleCard {
	return model.Permanent(face("Patchwork Banner", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseType),
			creaturesOfChosenTypeGet(model.Fixed(model.PT{Power: 1, Toughness: 1})),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
