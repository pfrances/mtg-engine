package cards

import "mtg-engine/model"

func seizeTheSpoils() *model.OracleCard {
	return model.Sorcery(face("Seize the Spoils", model.CopiableValues{
		AdditionalCost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.CreateTokens(model.TreasureToken(), 1)
			})},
		},
	}))
}
