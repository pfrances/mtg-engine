package cards

import "mtg-engine/model"

// Far: Return target creature to its owner's hand. Fuse.
// Away: Target player sacrifices a creature of their choice. Fuse.
func farAway() *model.OracleCard {
	far := model.Instant(face("Far", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) })},
		},
	}))
	away := model.Instant(face("Away", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) { ctx.SacrificeChosen(1, creature(), targets...) })},
		},
	}))
	return model.Split(far, away, true)
}
