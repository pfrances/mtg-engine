package cards

import "mtg-engine/model"

func undergroundRiver() *model.OracleCard {
	return painManaSource("Underground River", blue, black)
}
