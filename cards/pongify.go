package cards

import "mtg-engine/model"

func pongify() *model.OracleCard {
	// That the creature can't be regenerated says nothing here, as the engine has no regeneration (701.19).
	return destroysAndGivesAToken("Pongify", creature(), apeToken())
}

// apeToken is a 3/3 green Ape creature token.
func apeToken() model.Token {
	return model.CreatureToken(3, 3, model.NewColors(model.ColorGreen), "Ape")
}
