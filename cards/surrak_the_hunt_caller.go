package cards

import "mtg-engine/model"

func surrakTheHuntCaller() *model.OracleCard {
	formidable := model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(func(v model.View, _ model.StepBegan) bool {
		return totalPower(v, v.Permanents(creatureYouControl())) >= 8
	})
	return creatureCard(face("Surrak, the Hunt Caller", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(formidable, model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}}})
			})).Paragraph(1),
		},
	}))
}
