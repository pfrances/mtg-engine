package cards

import "mtg-engine/model"

// Walking Ballista enters with X +1/+1 counters on it.
// {4}: Put a +1/+1 counter on Walking Ballista.
// Remove a +1/+1 counter from Walking Ballista: It deals 1 damage to any target.
// (Only its cost is modeled.)
func walkingBallista() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Walking Ballista", ManaCost: model.ManaCost{X: 2}, Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes: model.ListOf("Construct"),
	})
}
