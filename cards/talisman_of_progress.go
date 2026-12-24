package cards

import "mtg-engine/model"

func talismanOfProgress() *model.OracleCard {
	return painManaSource("Talisman of Progress", white, blue)
}
