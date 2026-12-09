package cards

import "mtg-engine/model"

func porcelainLegionnaire() *model.OracleCard {
	return creatureCard(face("Porcelain Legionnaire", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
	}))
}
