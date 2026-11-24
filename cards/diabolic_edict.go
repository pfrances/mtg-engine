package cards

import "mtg-engine/model"

// Target player sacrifices a creature.
func diabolicEdict() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Diabolic Edict", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
	}, model.OnTarget(model.TargetAPlayer(nil), func(ctx model.Ctx, target model.PlayerID) {
		ctx.SacrificeChosen(1, creature(), target)
	}))
}
