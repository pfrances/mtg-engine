package cards

import "mtg-engine/model"

func broodstar() *model.OracleCard {
	return creatureCard(face("Broodstar", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Cast:      affinityFor(artifact()),
		Abilities: []model.Ability{model.PowerAndToughnessEqualTo(artifactsYouControl)},
	}))
}
