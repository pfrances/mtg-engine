package cards

import "mtg-engine/model"

func exoticOrchard() *model.OracleCard {
	return model.Permanent(face("Exotic Orchard", model.CopiableValues{
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindOpponentLandColor}},
	}))
}
