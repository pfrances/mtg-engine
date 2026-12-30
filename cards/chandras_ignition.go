package cards

import "mtg-engine/model"

func chandrasIgnition() *model.OracleCard {
	return model.Sorcery(face("Chandra's Ignition", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, source := range targets {
					others := ctx.Permanents(where(creature(), func(_ model.View, o model.Object) bool { return o.ID != source }))
					to := append(model.RecipientObjects(others...), model.RecipientPlayers(ctx.Opponents()...)...)
					ctx.Damage(source, ctx.Object(source).Power, to...)
				}
			})},
		},
	}))
}
