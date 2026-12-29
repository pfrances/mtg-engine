package cards

import "mtg-engine/model"

func necroticHex() *model.OracleCard {
	return model.Sorcery(face("Necrotic Hex", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.SacrificeChosen(6, creature(), ctx.Players()...)
			ctx.CreateTokensAs(model.Entering{Tapped: true}, zombieToken(), 6)
		})}},
	}))
}
