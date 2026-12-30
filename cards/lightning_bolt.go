package cards

import "mtg-engine/model"

func lightningBolt() *model.OracleCard {
	return model.Instant(face("Lightning Bolt", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 3, targets...) })},
		},
	}))
}
