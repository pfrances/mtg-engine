package cards

import "mtg-engine/model"

func carrionFeeder() *model.OracleCard {
	return creatureCard(face("Carrion Feeder", model.CopiableValues{
		Abilities: []model.Ability{
			cantBlock(),
			model.ActivatedAbility{
				Cost:   model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) }),
			},
		},
	}))
}
