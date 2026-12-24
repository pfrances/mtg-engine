package cards

import "mtg-engine/model"

func reconnaissancePartition() *model.OracleCard {
	return model.Permanent(face("Reconnaissance Partition", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithCounters("This creature enters with two charge counters on it.", model.CounterKindCharge, 2),
			model.ActivatedAbility{
				// "A counter" is one of any kind, so it is removed from among the one permanent, this one.
				Cost: model.Cost{Tap: true, RemoveCountersAmong: model.CountersAmongCost{N: 1, Filter: new(this())}},
				Effect: model.Choose(1, 1,
					model.NewMode("Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.", model.Do(func(ctx model.Ctx) { searchesForABasicLand(ctx, ctx.You(), true) })),
					model.NewMode("Draw a card.", model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })),
				),
			},
		},
	}))
}
