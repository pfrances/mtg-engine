package cards

import "mtg-engine/model"

// Toxic 1.
// Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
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
