package cards

import "mtg-engine/model"

// youCantLoseAndOpponentsCantWin is "You can't lose the game and your opponents can't win the game.".
func youCantLoseAndOpponentsCantWin() model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
		{Mod: model.CantLoseGame{Players: model.You()}},
		{Mod: model.CantWinGame{Players: model.AnOpponent()}},
	}}}
}
