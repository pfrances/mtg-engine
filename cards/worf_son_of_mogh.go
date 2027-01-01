package cards

import "mtg-engine/model"

func worfSonOfMogh() *model.OracleCard {
	return creatureCard(face("Worf, Son of Mogh", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Officer")}))),
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(officerToken(), 1) })).Paragraph(3),
		},
	}))
}

func officerToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorRed), "Officer")
}
