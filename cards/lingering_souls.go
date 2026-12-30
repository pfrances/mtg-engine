package cards

import "mtg-engine/model"

func lingeringSouls() *model.OracleCard {
	return model.Sorcery(face("Lingering Souls", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(1, black)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.CreateTokens(spiritToken(), 2)
		})}},
	}))
}
