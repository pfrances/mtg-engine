package cards

import "mtg-engine/model"

func commandersSphere() *model.OracleCard {
	return model.Permanent(face("Commander's Sphere", model.CopiableValues{
		Abilities: []model.Ability{
			addsCommanderIdentityColor(),
			model.ActivatedAbility{
				Cost:   model.Cost{SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
