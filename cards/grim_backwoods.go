package cards

import "mtg-engine/model"

func grimBackwoods() *model.OracleCard {
	return model.Permanent(face("Grim Backwoods", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, black, green), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
