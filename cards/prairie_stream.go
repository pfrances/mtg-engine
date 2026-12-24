package cards

import "mtg-engine/model"

func prairieStream() *model.OracleCard {
	return battleLand("Prairie Stream", white, blue)
}
