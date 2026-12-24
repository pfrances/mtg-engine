package cards

import "mtg-engine/model"

func desolateLighthouse() *model.OracleCard {
	return model.Permanent(face("Desolate Lighthouse", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1, blue, red), Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.Discard(model.Discarding{N: 1}, ctx.You())
			})},
		},
	}))
}
