package cards

import "mtg-engine/model"

func forebodingRuins() *model.OracleCard {
	return revealLand("Foreboding Ruins", "As this land enters, you may reveal a Swamp or Mountain card from your hand. If you don't, this land enters tapped.",
		"Swamp", "Mountain", black, red)
}
