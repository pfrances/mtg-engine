package cards

import "mtg-engine/model"

func battlefieldForge() *model.OracleCard {
	return painManaSource("Battlefield Forge", red, white)
}
