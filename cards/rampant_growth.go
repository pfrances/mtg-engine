package cards

import "mtg-engine/model"

func rampantGrowth() *model.OracleCard {
	return model.Sorcery(face("Rampant Growth", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { searchesForABasicLand(ctx, ctx.You(), true) })},
		},
	}))
}
