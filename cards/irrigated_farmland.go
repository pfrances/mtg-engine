package cards

import "mtg-engine/model"

func irrigatedFarmland() *model.OracleCard {
	return cyclingDualLand("Irrigated Farmland", white, blue)
}
