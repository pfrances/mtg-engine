package cards

import "mtg-engine/model"

func tranquilThicket() *model.OracleCard {
	return landFace("Tranquil Thicket", green, model.EntersTapped(), model.Cycling(model.Cost{Mana: cost(0, green)}))
}
