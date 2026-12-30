package cards

import "mtg-engine/model"

func remoteIsle() *model.OracleCard {
	return landFace("Remote Isle", blue, model.EntersTapped(), model.Cycling(model.Cost{Mana: cost(2)}))
}
