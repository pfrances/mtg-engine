package cards

import "mtg-engine/model"

func wojekInvestigator() *model.OracleCard {
	return creatureCard(face("Wojek Investigator", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				yours := len(ctx.Hand(ctx.You(), model.ObjectFilter{}))
				for _, opponent := range ctx.Opponents() {
					if len(ctx.Hand(opponent, model.ObjectFilter{})) > yours {
						investigate(ctx)
					}
				}
			})).Paragraph(2),
		},
	}))
}
