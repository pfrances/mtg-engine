package cards

import "mtg-engine/model"

func atsushiTheBlazingSky() *model.OracleCard {
	return creatureCard(face("Atsushi, the Blazing Sky", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.This()), model.ChooseOne(
				model.NewMode("Exile the top two cards of your library. Until the end of your next turn, you may play those cards.",
					model.Do(func(ctx model.Ctx) { exileTopToPlay(ctx, 2, model.UntilEndOfYourNextTurn) })),
				model.NewMode("Create three Treasure tokens.", model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 3) })),
			)).Paragraph(2),
		},
	}))
}
