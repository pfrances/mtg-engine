package cards

import "mtg-engine/model"

func ghaltaPrimalHunger() *model.OracleCard {
	return creatureCard(face("Ghalta, Primal Hunger", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Cast: func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
			return cost.Less(model.Generic(max(0, totalPower(v, v.Permanents(creatureYouControl())))))
		},
	}))
}
