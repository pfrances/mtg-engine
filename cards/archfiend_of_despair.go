package cards

import "mtg-engine/model"

func archfiendOfDespair() *model.OracleCard {
	return creatureCard(face("Archfiend of Despair", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CantGainLife{Players: model.AnOpponent()}}}}},
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
				// What one opponent loses changes what no other one has lost, so losing it in turn is losing it at once.
				for _, p := range ctx.Opponents() {
					ctx.LoseLife(ctx.LifeLost(p), p)
				}
			})).Paragraph(3),
		},
	}))
}
