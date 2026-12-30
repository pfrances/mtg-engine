package cards

import "mtg-engine/model"

func spireGolem() *model.OracleCard {
	return creatureCard(face("Spire Golem", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Cast:     affinityFor(landOfType("Island")),
	}))
}
