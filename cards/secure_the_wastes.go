package cards

import "mtg-engine/model"

func secureTheWastes() *model.OracleCard {
	return model.Instant(face("Secure the Wastes", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.CreateTokens(warriorToken(), ctx.X())
		})}},
	}))
}

// warriorToken is a "1/1 white Warrior creature token".
func warriorToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), warrior)
}
