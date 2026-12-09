package cards

import "mtg-engine/model"

// All creatures lose flying.
func gravitySphere() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Gravity Sphere", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creature()},
				Mods:    []model.Mod{model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
		},
	})), "the world rule (704.5k), which the engine doesn't apply")
}
