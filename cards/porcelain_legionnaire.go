package cards

import "mtg-engine/model"

// ({W/P} can be paid with either {W} or 2 life.)
// First strike.
func porcelainLegionnaire() *model.OracleCard {
	return creatureCard(face("Porcelain Legionnaire", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
	}))
}
