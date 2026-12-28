package cards

import "mtg-engine/model"

func chainReaction() *model.OracleCard {
	return model.Sorcery(face("Chain Reaction", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				creatures := ctx.Permanents(creature())
				ctx.Damage(ctx.Source(), len(creatures), model.RecipientObjects(creatures...)...)
			})},
		},
	}))
}
