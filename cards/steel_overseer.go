package cards

import "mtg-engine/model"

func steelOverseer() *model.OracleCard {
	return creatureCard(face("Steel Overseer", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(artifactCreatureYouControl())...)
			})},
		},
	}))
}
