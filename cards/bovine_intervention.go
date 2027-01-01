package cards

import "mtg-engine/model"

func bovineIntervention() *model.OracleCard {
	return destroysAndGivesAToken("Bovine Intervention", artifactOrCreature(), oxToken())
}

func oxToken() model.Token {
	return model.CreatureToken(2, 2, model.NewColors(model.ColorWhite), "Ox")
}
