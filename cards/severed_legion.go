package cards

import "mtg-engine/model"

func severedLegion() *model.OracleCard {
	return creatureCard(face("Severed Legion", model.CopiableValues{
		Keywords: keywords(model.KeywordFear),
	}))
}
