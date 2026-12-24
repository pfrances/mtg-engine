package cards

import "mtg-engine/model"

func christineChapelCombatMedic() *model.OracleCard {
	return creatureCard(face("Christine Chapel, Combat Medic", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.GainLife(differentlyNamed(ctx, ctx.Permanents(youControl(land()))), ctx.You())
			})).Paragraph(1),
			model.Whenever(model.GainsLife(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
