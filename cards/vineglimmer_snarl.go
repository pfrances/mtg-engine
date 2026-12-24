package cards

import "mtg-engine/model"

func vineglimmerSnarl() *model.OracleCard {
	return revealLand("Vineglimmer Snarl", "As this land enters, you may reveal a Forest or Island card from your hand. If you don't, this land enters tapped.",
		"Forest", "Island", green, blue)
}
