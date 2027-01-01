package cards

import "mtg-engine/model"

func beastWithin() *model.OracleCard {
	return destroysAndGivesAToken("Beast Within", model.ObjectFilter{}, beastToken())
}

func beastToken() model.Token {
	return model.CreatureToken(3, 3, model.NewColors(model.ColorGreen), "Beast")
}
