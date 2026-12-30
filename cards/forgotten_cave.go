package cards

import "mtg-engine/model"

func forgottenCave() *model.OracleCard {
	return landFace("Forgotten Cave", red, model.EntersTapped(), model.Cycling(model.Cost{Mana: cost(0, red)}))
}
