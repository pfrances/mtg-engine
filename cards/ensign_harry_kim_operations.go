package cards

import "mtg-engine/model"

func ensignHarryKimOperations() *model.OracleCard {
	stronger := model.Enters(model.A(another(creatureYouControl()))).If(func(v model.View, entered model.List[model.EnteredZone]) bool {
		e, ok := entered.First()
		return ok && v.Object(e.Object).Power > v.Object(v.Source()).Power // 603.4
	})
	return creatureCard(face("Ensign Harry Kim, Operations", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(stronger, model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana:                model.ManaCost{Generic: 2},
					RemoveCountersAmong: model.CountersAmongCost{N: 2, Kind: model.CounterKindPlusOnePlusOne, Filter: new(creatureYouControl())},
				},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
