package cards

import "mtg-engine/model"

func kimoyoBeads() *model.OracleCard {
	return model.Permanent(face("Kimoyo Beads", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.ChooseOne(
				model.NewMode("AV Bead — Draw a card.", model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })),
				model.NewMode("Communication Bead — Create two 1/1 white Soldier creature tokens.",
					model.Do(func(ctx model.Ctx) { ctx.CreateTokens(soldierToken(), 2) })),
				model.NewMode("Prime Bead — You gain 3 life. Exile this artifact, then return it to the battlefield under its owner's control.",
					model.Do(func(ctx model.Ctx) {
						ctx.GainLife(3, ctx.You())
						ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, model.Became(ctx.Exile(ctx.Source()))...)
					})),
			).NotChosen()).Paragraph(1),
		},
	}))
}
