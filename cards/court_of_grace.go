package cards

import "mtg-engine/model"

func courtOfGrace() *model.OracleCard {
	return model.Permanent(face("Court of Grace", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				if youreTheMonarch(ctx) {
					ctx.CreateTokens(angelToken(4), 1)
					return
				}
				ctx.CreateTokens(spiritToken(), 1)
			})).Paragraph(2),
		},
	}))
}

func spiritToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Spirit Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Spirit"), Power: 1, Toughness: 1,
		ColorIndicator: model.NewColors(model.ColorWhite), Keywords: keywords(model.KeywordFlying),
	})
}
