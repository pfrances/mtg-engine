package cards

import "mtg-engine/model"

func thoughtcast() *model.OracleCard {
	return model.Sorcery(face("Thoughtcast", model.CopiableValues{
		Cast: func(v model.View, _ model.Casting, cost model.Cost) model.Cost { // 702.41a
			return cost.Less(model.Generic(len(v.Permanents(youControl(artifact())))))
		},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })},
		},
	}))
}
