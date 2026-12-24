package cards

import "mtg-engine/model"

func ghostlyPrison() *model.OracleCard {
	return model.Permanent(face("Ghostly Prison", model.CopiableValues{Abilities: []model.Ability{unlessTheyPayTwo()}}))
}
