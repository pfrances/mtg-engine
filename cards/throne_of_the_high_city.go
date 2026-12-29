package cards

import "mtg-engine/model"

func throneOfTheHighCity() *model.OracleCard {
	return model.Permanent(face("Throne of the High City", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Mana: model.Generic(4), Tap: true, SacrificeSelf: true}, Effect: model.Do(becomeMonarch)},
		},
	}))
}
