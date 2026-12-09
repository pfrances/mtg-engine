package cards

import "mtg-engine/model"

func veneratedRotpriest() *model.OracleCard {
	return model.Permanent(face("Venerated Rotpriest", model.CopiableValues{
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.BecomesTheTargetOf(model.A(creatureYouControl()), model.A(model.ObjectFilter{})), model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
				ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
			})).Paragraph(2),
		},
	}))
}
