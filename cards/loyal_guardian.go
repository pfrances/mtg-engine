package cards

import "mtg-engine/model"

func loyalGuardian() *model.OracleCard {
	lieutenant := model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(func(v model.View, _ model.StepBegan) bool {
		return youControlYourCommander(v)
	})
	return creatureCard(face("Loyal Guardian", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(lieutenant, model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(creatureYouControl())...)
			})).Paragraph(2),
		},
	}))
}
