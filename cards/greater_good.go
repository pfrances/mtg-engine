package cards

import "mtg-engine/model"

func greaterGood() *model.OracleCard {
	return model.Permanent(face("Greater Good", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(ctx.Object(ctx.Paid()[0]).Power, ctx.You()) // its power as it last was (608.2h)
				ctx.Discard(model.Discarding{N: 3}, ctx.You())
			})},
		},
	}))
}
