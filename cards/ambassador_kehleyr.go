package cards

import "mtg-engine/model"

func ambassadorKEhleyr() *model.OracleCard {
	// Nothing is revealed, as the engine has no hidden information to show.
	return creatureCard(face("Ambassador K'Ehleyr", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat), model.Do(func(ctx model.Ctx) {
				players := ctx.Players()
				nonlands := 0
				for _, p := range players {
					for _, id := range ctx.LookAtTop(p, 1) {
						if !ctx.Object(id).Types.Has(model.CardTypeLand) {
							nonlands++
						}
					}
				}
				ctx.Draw(1, players...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, nonlands, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
