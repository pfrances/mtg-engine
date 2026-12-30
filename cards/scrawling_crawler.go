package cards

import "mtg-engine/model"

func scrawlingCrawler() *model.OracleCard {
	return creatureCard(face("Scrawling Crawler", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.Players()...) })).Paragraph(1),
			model.WheneverThat(model.Draws(model.AnOpponent()), model.DoThat(func(ctx model.Ctx, drawn model.Drawn) { ctx.LoseLife(1, drawn.Player) })).Paragraph(2),
		},
	}))
}
