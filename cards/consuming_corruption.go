package cards

import "mtg-engine/model"

func consumingCorruption() *model.OracleCard {
	return corrupting("Consuming Corruption", creatureOrPlaneswalker())
}
