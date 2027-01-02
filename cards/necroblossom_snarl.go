package cards

import "mtg-engine/model"

func necroblossomSnarl() *model.OracleCard {
	return revealLand("Necroblossom Snarl", "As this land enters, you may reveal a Swamp or Forest card from your hand. If you don't, this land enters tapped.", "Swamp", "Forest", black, green)
}
