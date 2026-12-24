package cards

import "mtg-engine/model"

func talismanOfConviction() *model.OracleCard {
	return painManaSource("Talisman of Conviction", red, white)
}

func talismanOfHierarchy() *model.OracleCard {
	return painManaSource("Talisman of Hierarchy", white, black)
}

func talismanOfIndulgence() *model.OracleCard {
	return painManaSource("Talisman of Indulgence", black, red)
}
