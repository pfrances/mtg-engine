package cards

import "mtg-engine/model"

func lonelySandbar() *model.OracleCard {
	return landFace("Lonely Sandbar", blue, model.EntersTapped(), model.Cycling(model.Cost{Mana: cost(0, blue)}))
}
