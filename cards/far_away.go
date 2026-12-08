package cards

import "mtg-engine/model"

// Far: Return target creature to its owner's hand. Fuse.
// Away: Target player sacrifices a creature of their choice. Fuse.
func farAway() *model.OracleCard {
	far := model.Instant(model.CopiableValues{
		Name: "Far", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) })},
		},
	})
	away := model.Instant(model.CopiableValues{
		Name: "Away", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, targets []model.PlayerID) { ctx.SacrificeChosen(1, creature(), targets...) })},
		},
	})
	return model.Split(far, away, true)
}
