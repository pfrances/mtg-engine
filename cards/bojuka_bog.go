package cards

import "mtg-engine/model"

func bojukaBog() *model.OracleCard {
	return model.Permanent(face("Bojuka Bog", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Enters(model.This()), model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				for _, p := range players {
					ctx.Exile(ctx.Graveyard(p, model.ObjectFilter{})...)
				}
			})).Paragraph(2),
			model.AddsMana(one(black)),
		},
	}))
}
