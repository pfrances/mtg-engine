package cards

import "mtg-engine/model"

func vanquishTheHorde() *model.OracleCard {
	return model.Sorcery(face("Vanquish the Horde", model.CopiableValues{
		Cast: func(v model.View, _ model.Casting, cost model.Cost) model.Cost { // 601.2f
			return cost.Less(model.Generic(len(v.Permanents(creature()))))
		},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(creature())...) })},
		},
	}))
}
