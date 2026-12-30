package cards

import "mtg-engine/model"

func contaminantGrafter() *model.OracleCard {
	return model.Permanent(face("Contaminant Grafter", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.OneOrMorePlayers()), model.Do(model.Ctx.Proliferate)).Paragraph(2),
			model.Whenever(
				model.BeginningOf(model.You(), model.StepEnd).If(func(v model.View, _ model.StepBegan) bool { return corrupted(v) }),
				model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					if land, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), land())); ok {
						ctx.PutOntoBattlefield(model.Entering{}, land)
					}
				})).Paragraph(3),
		},
	}))
}
