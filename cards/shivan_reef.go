package cards

import "mtg-engine/model"

func shivanReef() *model.OracleCard {
	return painManaSource("Shivan Reef", blue, red)
}
