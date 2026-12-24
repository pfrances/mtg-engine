package cards

import "mtg-engine/model"

func frostboilSnarl() *model.OracleCard {
	return revealLand("Frostboil Snarl", "As this land enters, you may reveal an Island or Mountain card from your hand. If you don't, this land enters tapped.",
		"Island", "Mountain", blue, red)
}
