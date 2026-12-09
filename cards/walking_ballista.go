package cards

import "mtg-engine/model"

func walkingBallista() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Walking Ballista", model.CopiableValues{})), "entering with X +1/+1 counters, and its two activated abilities: only its cost is modeled")
}
