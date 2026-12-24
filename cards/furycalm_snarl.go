package cards

import "mtg-engine/model"

func furycalmSnarl() *model.OracleCard {
	return revealLand("Furycalm Snarl", "As this land enters, you may reveal a Mountain or Plains card from your hand. If you don't, this land enters tapped.",
		"Mountain", "Plains", red, white)
}
