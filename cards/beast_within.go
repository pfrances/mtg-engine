package cards

import "mtg-engine/model"

func beastWithin() *model.OracleCard {
	return model.Instant(face("Beast Within", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				for _, target := range targets {
					ctx.CreateTokensFor(ctx.Object(target).Controller, beastToken(), 1) // as it last was (608.2h)
				}
			})},
		},
	}))
}

func beastToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Beast Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Beast"),
		Power: 3, Toughness: 3, ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
