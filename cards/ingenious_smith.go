package cards

import "mtg-engine/model"

func ingeniousSmith() *model.OracleCard {
	artifacts := model.OneOrMore(artifact()).ControlledBy(model.You())
	return creatureCard(face("Ingenious Smith", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				revealFromTheTop(ctx, 4, artifact(), onTheBottomInARandomOrder())
			})).Paragraph(1),
			model.Whenever(model.Enters(artifacts), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).TriggersOnceEachTurn().Paragraph(2),
		},
	}))
}
