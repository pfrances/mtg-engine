package cards

import "mtg-engine/model"

func geierReachSanitarium() *model.OracleCard {
	return model.Permanent(face("Geier Reach Sanitarium", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.Players()...)
					ctx.Discard(model.Discarding{N: 1}, ctx.Players()...)
				}),
			},
		},
	}))
}
