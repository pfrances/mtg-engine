package cards

import "mtg-engine/model"

func skylineDespot() *model.OracleCard {
	return model.Permanent(face("Skyline Despot", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(2),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return youreTheMonarch(v) }),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(), 1) })).Paragraph(3),
		},
	}))
}

func dragonToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Dragon Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dragon"), Power: 5, Toughness: 5,
		ColorIndicator: model.NewColors(model.ColorRed), Keywords: keywords(model.KeywordFlying),
	})
}
