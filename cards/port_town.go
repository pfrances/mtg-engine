package cards

import "mtg-engine/model"

func portTown() *model.OracleCard {
	return revealLand("Port Town", "As this land enters, you may reveal a Plains or Island card from your hand. If you don't, this land enters tapped.",
		"Plains", "Island", white, blue)
}
