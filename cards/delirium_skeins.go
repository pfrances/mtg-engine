package cards

import "mtg-engine/model"

func deliriumSkeins() *model.OracleCard {
	return model.Sorcery(face("Delirium Skeins", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Discard(model.Discarding{N: 3}, ctx.Players()...)
		})}},
	}))
}
