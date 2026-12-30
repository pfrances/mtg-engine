package cards

import "mtg-engine/model"

func sulfurousSprings() *model.OracleCard {
	return painManaSource("Sulfurous Springs", black, red)
}
