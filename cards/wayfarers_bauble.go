package cards

import "mtg-engine/model"

func wayfarersBauble() *model.OracleCard {
	return model.Permanent(face("Wayfarer's Bauble", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true}, Effect: model.Do(func(ctx model.Ctx) {
				searchesForABasicLand(ctx, ctx.You(), true)
			})},
		},
	}))
}
