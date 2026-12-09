package cards

import "mtg-engine/model"

// This spell costs {2} less to cast if your opponents control three or more creatures.
// Reach.
func lashwhipPredator() *model.OracleCard {
	return model.Permanent(face("Lashwhip Predator", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordReach),
		Cast: model.CostsLessIf(2, func(v model.View, _ model.Casting) bool {
			return len(v.Permanents(anOpponentControls(creature()))) >= 3
		}),
	}))
}
