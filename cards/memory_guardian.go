package cards

import "mtg-engine/model"

func memoryGuardian() *model.OracleCard {
	return creatureCard(face("Memory Guardian", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Cast:     affinityFor(artifact()),
	}))
}
