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

func spiderToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Spider Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Spider"), Power: 1, Toughness: 2,
		ColorIndicator: model.NewColors(model.ColorGreen), Keywords: keywords(model.KeywordReach),
	})
}
