package cards

import "mtg-engine/model"

func arastaOfTheEndlessWeb() *model.OracleCard {
	instantOrSorcery := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}
	return creatureCard(face("Arasta of the Endless Web", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.AnOpponent(), model.A(instantOrSorcery)), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(spiderToken(), 1) })).Paragraph(2),
		},
	}))
}

func spiderToken() model.Token {
	return model.CreatureToken(1, 2, model.NewColors(model.ColorGreen), "Spider").With(model.KeywordReach)
}
