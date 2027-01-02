package cards

import "mtg-engine/model"

func corpsejackMenace() *model.OracleCard {
	return model.Permanent(face("Corpsejack Menace", model.CopiableValues{
		Abilities: []model.Ability{plusOneCountersOnYourCreatures(
			"If one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on it instead.", twiceThePlusOnes)},
	}))
}
