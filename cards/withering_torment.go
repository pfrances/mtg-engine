package cards

import "mtg-engine/model"

func witheringTorment() *model.OracleCard {
	creatureOrEnchantment := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypeEnchantment)}
	return model.Instant(face("Withering Torment", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrEnchantment), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
			ctx.LoseLife(2, ctx.You())
		})}},
	}))
}
