package cards

import "mtg-engine/model"

func theGreatMound() *model.OracleCard {
	return model.Permanent(face("The Great Mound", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(3), Tap: true}, Effect: model.Do(createTappedVibranium)},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(6), Tap: true}, Effect: model.Do(drawACard)},
		},
	}))
}
