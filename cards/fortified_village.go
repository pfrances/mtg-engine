package cards

import "mtg-engine/model"

func fortifiedVillage() *model.OracleCard {
	return revealLand("Fortified Village", "As this land enters, you may reveal a Forest or Plains card from your hand. If you don't, this land enters tapped.",
		"Forest", "Plains", green, white)
}
