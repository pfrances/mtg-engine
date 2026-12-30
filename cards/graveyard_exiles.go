package cards

import "mtg-engine/model"

// exileTargetPlayersGraveyard is "exile target player's graveyard".
func exileTargetPlayersGraveyard() model.Effect {
	return model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
		for _, p := range players {
			ctx.Exile(ctx.Graveyard(p, model.ObjectFilter{})...)
		}
	})
}
