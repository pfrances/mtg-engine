package cards

import "mtg-engine/model"

func hardenedScales() *model.OracleCard {
	return model.Permanent(face("Hardened Scales", model.CopiableValues{
		Abilities: []model.Ability{plusOneCountersOnYourCreatures(
			"If one or more +1/+1 counters would be put on a creature you control, that many plus one +1/+1 counters are put on it instead.", plusOneMore)},
	}))
}
