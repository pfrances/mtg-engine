package cards

import "mtg-engine/model"

func devotedDruid() *model.OracleCard {
	return creatureCard(face("Devoted Druid", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{green: 1}),
			model.ActivatedAbility{
				Cost:   model.Cost{PutCounters: model.CounterCost{Kind: model.CounterKindMinusOneMinusOne, N: 1}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Untap(ctx.Source()) }),
			},
		},
	}))
}
