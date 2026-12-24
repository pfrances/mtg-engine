package cards

import "mtg-engine/model"

func shineshadowSnarl() *model.OracleCard {
	return revealLand("Shineshadow Snarl", "As this land enters, you may reveal a Plains or Swamp card from your hand. If you don't, this land enters tapped.",
		"Plains", "Swamp", white, black)
}
