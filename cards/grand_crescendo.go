package cards

import "mtg-engine/model"

func grandCrescendo() *model.OracleCard {
	return model.Instant(face("Grand Crescendo", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(citizenToken(), ctx.X())
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: youControl(creature())},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
				})
			})},
		},
	}))
}

// citizenToken is the 1/1 green and white Citizen creature token.
func citizenToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Citizen Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Citizen"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorGreen, model.ColorWhite),
	})
}
