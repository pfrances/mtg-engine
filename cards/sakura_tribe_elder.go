package cards

import "mtg-engine/model"

func sakuraTribeElder() *model.OracleCard {
	return model.Permanent(face("Sakura-Tribe Elder", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { searchesForABasicLand(ctx, ctx.You(), true) }),
			},
		},
	}))
}
