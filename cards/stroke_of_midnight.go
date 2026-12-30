package cards

import "mtg-engine/model"

func strokeOfMidnight() *model.OracleCard {
	return model.Instant(face("Stroke of Midnight", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(nonland()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				for _, target := range targets {
					ctx.CreateTokensFor(ctx.Object(target).Controller, humanToken(), 1) // as it last was (608.2h)
				}
			})},
		},
	}))
}

// humanToken is a "1/1 white Human creature token".
func humanToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Human Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorWhite),
	})
}
