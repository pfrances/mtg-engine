package cards

import "mtg-engine/model"

func chokedEstuary() *model.OracleCard {
	return revealLand("Choked Estuary", "As this land enters, you may reveal an Island or Swamp card from your hand. If you don't, this land enters tapped.",
		"Island", "Swamp", blue, black)
}
