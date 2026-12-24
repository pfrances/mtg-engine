package cards

import "mtg-engine/model"

func hedronArchive() *model.OracleCard {
	return model.Permanent(face("Hedron Archive", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 2}),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) }),
			},
		},
	}))
}
