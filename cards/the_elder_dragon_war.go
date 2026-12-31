package cards

import "mtg-engine/model"

func theElderDragonWar() *model.OracleCard {
	return model.Permanent(face("The Elder Dragon War", model.CopiableValues{
		Keywords: keywords(model.KeywordReadAhead),
		Abilities: []model.Ability{
			model.Chapter(1, model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 2, append(model.RecipientObjects(ctx.Permanents(creature())...), model.RecipientPlayers(ctx.Opponents()...)...)...)
			})).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) {
				hand := len(ctx.Hand(ctx.You(), model.ObjectFilter{}))
				n := ctx.ChooseNumber(ctx.You(), model.Purpose{Action: model.ActionDiscard}, 0, hand)
				ctx.Draw(len(ctx.Discard(model.Discarding{N: n}, ctx.You())), ctx.You())
			})).Paragraph(3),
			model.Chapter(3, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(4), 1) })).Paragraph(4),
		},
	}))
}
