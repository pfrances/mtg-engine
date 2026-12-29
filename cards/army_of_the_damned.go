package cards

import "mtg-engine/model"

func armyOfTheDamned() *model.OracleCard {
	return model.Sorcery(face("Army of the Damned", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(7, black, black, black)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.CreateTokensAs(model.Entering{Tapped: true}, zombieToken(), 13)
		})}},
	}))
}
