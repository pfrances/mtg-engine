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
func citizenToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorGreen, model.ColorWhite), "Citizen")
}
