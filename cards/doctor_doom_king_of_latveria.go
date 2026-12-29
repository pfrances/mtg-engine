package cards

import "mtg-engine/model"

func doctorDoomKingOfLatveria() *model.OracleCard {
	return creatureCard(face("Doctor Doom, King of Latveria", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Discards(model.You(), model.OneOrMore(land())), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(2, ctx.Opponents()...)
			})).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat), model.On(model.TargetPermanent(youControl(villain())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordMenace)}}})
				ctx.Connive(1, targets...)
			})).Paragraph(2),
		},
	}))
}
