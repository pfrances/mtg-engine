package cards

import "mtg-engine/model"

// All creatures lose flying.
// Left out: the world rule (704.5k), which no other world permanent of the catalog needs.
func gravitySphere() *model.OracleCard {
	return model.Permanent(face("Gravity Sphere", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creature()},
				Mods:    []model.Mod{model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
		},
	}))
}
