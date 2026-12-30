package cards

import "mtg-engine/model"

func skylineDespot() *model.OracleCard {
	return model.Permanent(face("Skyline Despot", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(2),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return youreTheMonarch(v) }),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(5), 1) })).Paragraph(3),
		},
	}))
}
