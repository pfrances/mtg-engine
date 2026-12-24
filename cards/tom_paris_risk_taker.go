package cards

import "mtg-engine/model"

func tomParisRiskTaker() *model.OracleCard {
	return creatureCard(face("Tom Paris, Risk-Taker", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: creatureYouControl()},
					Mods: []model.Mod{model.AddKeywords{Keywords: keywords(
						model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordVigilance, model.KeywordHaste,
					)}},
				})
			})).Paragraph(1),
		},
	}))
}
