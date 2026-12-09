package cards

import "mtg-engine/model"

// Target player sacrifices a creature.
func diabolicEdict() *model.OracleCard {
	return model.Instant(face("Diabolic Edict", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) {
				ctx.SacrificeChosen(1, creature(), targets...)
			})},
		},
	}))
}
