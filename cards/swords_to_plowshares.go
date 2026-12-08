package cards

import "mtg-engine/model"

// Exile target creature. Its controller gains life equal to its power.
func swordsToPlowshares() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				for _, target := range targets {
					it := ctx.Object(target) // as it last was (608.2h)
					ctx.GainLife(it.Power, it.Controller)
				}
			})},
		},
	})
}
