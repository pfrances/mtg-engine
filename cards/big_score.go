package cards

import "mtg-engine/model"

func bigScore() *model.OracleCard {
	return model.Instant(face("Big Score", model.CopiableValues{
		AdditionalCost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.CreateTokens(model.TreasureToken(), 2)
			})},
		},
	}))
}
