package cards

import "mtg-engine/model"

func abundantCountryside() *model.OracleCard {
	return model.Permanent(face("Abundant Countryside", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			addsAnyColorForCreatureSpells(),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(6), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(shapeshifterToken(1, 1), 1) }),
			},
		},
	}))
}
