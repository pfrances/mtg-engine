package cards

import "mtg-engine/model"

func mazemindTome() *model.OracleCard {
	aPageCounter := model.CounterCost{Kind: model.CounterKindPage, N: 1}
	// "When there are four or more page counters on this artifact" is a state trigger (603.8).
	full := func(v model.View) bool { return v.Object(v.Source()).Counters.Of(model.CounterKindPage) >= 4 }
	return model.Permanent(face("Mazemind Tome", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true, PutCounters: aPageCounter},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }),
			},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2), Tap: true, PutCounters: aPageCounter},
				Effect: model.Do(drawACard),
			},
			model.Whenever(model.State(full), model.Do(func(ctx model.Ctx) {
				if len(ctx.Exile(ctx.Source())) > 0 { // "If you do" (118.12)
					ctx.GainLife(4, ctx.You())
				}
			})).Paragraph(3),
		},
	}))
}
