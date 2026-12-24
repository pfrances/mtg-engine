package cards

import "mtg-engine/model"

func mindStone() *model.OracleCard {
	return model.Permanent(face("Mind Stone", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
