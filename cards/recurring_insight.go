package cards

import "mtg-engine/model"

func recurringInsight() *model.OracleCard {
	return model.Sorcery(face("Recurring Insight", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, targets []model.PlayerID) {
				for _, p := range targets {
					ctx.Draw(len(ctx.Hand(p, model.ObjectFilter{})), ctx.You())
				}
			})},
		},
	}))
}
