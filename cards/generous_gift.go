package cards

import "mtg-engine/model"

func generousGift() *model.OracleCard {
	return destroysAndGivesAToken("Generous Gift", model.ObjectFilter{}, elephantToken())
}

func elephantToken() model.Token {
	return model.CreatureToken(3, 3, model.NewColors(model.ColorGreen), "Elephant")
}
