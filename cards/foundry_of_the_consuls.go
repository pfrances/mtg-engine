package cards

import "mtg-engine/model"

func foundryOfTheConsuls() *model.OracleCard {
	return model.Permanent(face("Foundry of the Consuls", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(5), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(thopterToken(), 2) }),
			},
		},
	}))
}
