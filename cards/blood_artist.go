package cards

import "mtg-engine/model"

func bloodArtist() *model.OracleCard {
	return model.Permanent(face("Blood Artist", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(creature())), model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				ctx.LoseLife(1, players...)
				ctx.GainLife(1, ctx.You())
			})).Paragraph(1),
		},
	}))
}
