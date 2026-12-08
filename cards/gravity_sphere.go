package cards

import "mtg-engine/model"

// All creatures lose flying.
// Left out: the world rule (704.5k), which no other world permanent of the catalog needs.
func gravitySphere() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Gravity Sphere", ManaCost: mana(2, model.ColorRed), Supertypes: model.NewSupertypeSet(model.SupertypeWorld), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "All creatures lose flying.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creature()},
				Mods:    []model.Mod{model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
		},
	})
}
