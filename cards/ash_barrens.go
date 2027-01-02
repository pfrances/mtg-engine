package cards

import "mtg-engine/model"

func ashBarrens() *model.OracleCard {
	return model.Permanent(face("Ash Barrens", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.Typecycling(model.Cost{Mana: cost(1)}, basicLand()),
		},
	}))
}
