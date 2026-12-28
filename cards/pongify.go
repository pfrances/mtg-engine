package cards

import "mtg-engine/model"

func pongify() *model.OracleCard {
	// That the creature can't be regenerated says nothing here, as the engine has no regeneration (701.19).
	return model.Instant(face("Pongify", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, id := range targets {
					controller := ctx.Object(id).Controller
					ctx.Destroy(id)
					ctx.CreateTokensFor(controller, apeToken(), 1)
				}
			})},
		},
	}))
}

// apeToken is a 3/3 green Ape creature token.
func apeToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ape Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Ape"),
		Power: 3, Toughness: 3, ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
