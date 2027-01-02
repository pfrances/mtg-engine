package cards

import "mtg-engine/model"

func highMarket() *model.OracleCard {
	return model.Permanent(face("High Market", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: youGainLife(1),
			},
		},
	}))
}
