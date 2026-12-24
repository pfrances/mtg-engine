package cards

import "mtg-engine/model"

func maturationChamber() *model.OracleCard {
	return model.Permanent(face("Maturation Chamber", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(artifact())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindCharge, 1, ctx.Source())
			})).Paragraph(1),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(4), Tap: true}, SorcerySpeed: true, Effect: model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(borgToken(), ctx.Object(ctx.Source()).Counters.Of(model.CounterKindCharge))
			})},
		},
	}))
}
