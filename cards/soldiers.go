package cards

import "mtg-engine/model"

// soldierToken is a "1/1 white Soldier creature token".
func soldierToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), "Soldier")
}
