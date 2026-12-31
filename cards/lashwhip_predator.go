package cards

import "mtg-engine/model"

func lashwhipPredator() *model.OracleCard {
	return model.Permanent(face("Lashwhip Predator", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordReach),
		Cast: model.CostsLessIf(2, func(v model.View, _ model.AnnouncedCasting) bool {
			return len(v.Permanents(anOpponentControls(creature()))) >= 3
		}),
	}))
}
