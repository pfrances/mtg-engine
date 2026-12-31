package cards

import "mtg-engine/model"

func taureanMauler() *model.OracleCard {
	return creatureCard(face("Taurean Mauler", model.CopiableValues{
		Abilities: []model.Ability{
			// Changeling, "this object is every creature type", a characteristic-defining ability (702.73a).
			model.Static{
				Effect: model.Continuous{
					Objects: model.Matching{Filter: this()},
					Mods:    []model.Mod{model.SetCreatureTypes{Types: model.Fixed(model.ListOf(model.CreatureTypes()...))}},
				},
				CharacteristicDefining: true,
			},
			model.Whenever(model.Cast(model.AnOpponent(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				}
			})).Paragraph(2),
		},
	}))
}
