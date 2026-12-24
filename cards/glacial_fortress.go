package cards

import "mtg-engine/model"

func glacialFortress() *model.OracleCard {
	return checkLand("Glacial Fortress", "This land enters tapped unless you control a Plains or an Island.", "Plains", "Island", white, blue)
}
