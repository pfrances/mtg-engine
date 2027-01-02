package cards

import "mtg-engine/model"

func rapidHybridization() *model.OracleCard {
	// That the creature can't be regenerated says nothing here, as the engine has no regeneration (701.19).
	return destroysAndGivesAToken("Rapid Hybridization", creature(), model.CreatureToken(3, 3, model.NewColors(green), "Frog", "Lizard"))
}
