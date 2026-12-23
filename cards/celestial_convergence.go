package cards

import (
	"slices"

	"mtg-engine/model"
)

func celestialConvergence() *model.OracleCard {
	return model.Permanent(face("Celestial Convergence", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithCounters("This enchantment enters with seven omen counters on it.", model.CounterKindOmen, 7),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.RemoveCounters(model.CounterKindOmen, 1, ctx.Source())
				if ctx.Object(ctx.Source()).Counters.Of(model.CounterKindOmen) > 0 {
					return
				}
				leaders := highestLife(ctx)
				if len(leaders) > 1 {
					ctx.DrawGame()
					return
				}
				ctx.WinGame(leaders[0])
			})).Paragraph(2),
		},
	}))
}

// highestLife returns the players with the highest life total.
func highestLife(v model.View) []model.PlayerID {
	players := v.Players()
	most := v.Life(players[0])
	for _, p := range players {
		most = max(most, v.Life(p))
	}
	return slices.DeleteFunc(players, func(p model.PlayerID) bool { return v.Life(p) < most })
}
