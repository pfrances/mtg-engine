package cards

import "mtg-engine/model"

func soulSnuffers() *model.OracleCard {
	return creatureCard(face("Soul Snuffers", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindMinusOneMinusOne, 1, ctx.Permanents(creature())...)
			})).Paragraph(1),
		},
	}))
}
