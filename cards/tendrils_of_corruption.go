package cards

import "mtg-engine/model"

func tendrilsOfCorruption() *model.OracleCard {
	return corrupting("Tendrils of Corruption", creature())
}
