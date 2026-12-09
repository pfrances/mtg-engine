package cards

import "mtg-engine/model"

// Walking Ballista enters with X +1/+1 counters on it.
// {4}: Put a +1/+1 counter on Walking Ballista.
// Remove a +1/+1 counter from Walking Ballista: It deals 1 damage to any target.
func walkingBallista() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Walking Ballista", model.CopiableValues{})), "entering with X +1/+1 counters, and its two activated abilities: only its cost is modeled")
}
