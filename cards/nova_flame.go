package cards

import "mtg-engine/model"

func novaFlame() *model.OracleCard {
	return model.Sorcery(face("Nova Flame", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, ctx.X(), targets...)
				for _, source := range targets {
					others := ctx.Permanents(where(creature(), func(_ model.View, o model.Object) bool { return o.ID != source }))
					ctx.Damage(source, ctx.Object(source).Power, model.RecipientObjects(others...)...)
				}
			})},
		},
	}))
}
