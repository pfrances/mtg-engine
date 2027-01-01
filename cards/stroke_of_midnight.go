package cards

import "mtg-engine/model"

func strokeOfMidnight() *model.OracleCard {
	return destroysAndGivesAToken("Stroke of Midnight", nonland(), humanToken())
}

// humanToken is a "1/1 white Human creature token".
func humanToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), human)
}
