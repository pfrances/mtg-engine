package cards

import "mtg-engine/model"

func archonOfCruelty() *model.OracleCard {
	cruelty := model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
		for _, opponent := range opponents {
			ctx.SacrificeChosen(1, creatureOrPlaneswalker(), opponent)
			ctx.Discard(model.Discarding{N: 1}, opponent)
			ctx.LoseLife(3, opponent)
			ctx.Draw(1, ctx.You())
			ctx.GainLife(3, ctx.You())
		}
	})
	return creatureCard(face("Archon of Cruelty", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), cruelty).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), cruelty).Paragraph(2),
		},
	}))
}
