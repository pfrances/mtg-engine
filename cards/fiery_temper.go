package cards

import "mtg-engine/model"

func fieryTemper() *model.OracleCard {
	return model.Instant(face("Fiery Temper", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 3, targets...) })},
		}, model.Madness(model.Cost{Mana: cost(0, model.ColorRed)}, 2)...),
	}))
}
