package cards

import "mtg-engine/model"

func loveSongOfNightAndDay() *model.OracleCard {
	return model.Permanent(face("Love Song of Night and Day", model.CopiableValues{
		Keywords: keywords(model.KeywordReadAhead),
		Abilities: []model.Ability{
			model.Chapter(1, model.On(model.TargetOpponent(), func(ctx model.Ctx, targets []model.PlayerID) {
				ctx.Draw(2, append(targets, ctx.You())...)
			})).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(loveSongBirdToken(), 1) })).Paragraph(3),
			model.Chapter(3, model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
			})).Paragraph(4),
		},
	}))
}

func loveSongBirdToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Bird Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bird"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorWhite), Keywords: model.NewKeywordSet(model.KeywordFlying),
	})
}
