package cards

import "mtg-engine/model"

func pantherRobot() *model.OracleCard {
	return creatureCard(face("Panther Robot", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordTrample),
		Cast:     affinityFor(artifact()),
	}))
}
