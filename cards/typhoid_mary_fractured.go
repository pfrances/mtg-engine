package cards

import "mtg-engine/model"

func typhoidMaryFractured() *model.OracleCard {
	youDiscardedACard := func(v model.View) bool { return v.CardsDiscarded(v.You()) > 0 }
	return creatureCard(face("Typhoid Mary, Fractured", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.ChooseOne(
				model.NewMode("Mary — Create a Treasure token.", model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 1) })),
				model.NewMode("Typhoid Mary — Draw a card.", model.Do(drawACard)),
				model.NewMode("Bloody Mary — Each opponent loses 2 life and you gain 2 life.", model.Do(func(ctx model.Ctx) {
					ctx.LoseLife(2, ctx.Opponents()...)
					ctx.GainLife(2, ctx.You())
				})),
			).AtRandomUnless(youDiscardedACard)).Paragraph(1),
		},
	}))
}
