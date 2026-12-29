package cards

import "mtg-engine/model"

func syphonFlesh() *model.OracleCard {
	return model.Sorcery(face("Syphon Flesh", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			sacrificed := ctx.SacrificeChosen(1, creature(), ctx.Opponents()...)
			ctx.CreateTokens(zombieToken(), len(sacrificed))
		})}},
	}))
}
