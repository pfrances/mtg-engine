package cards

import "mtg-engine/model"

// Other tapped creatures you control have indestructible.
// (Lorwyn Eclipsed.)
func adeptWatershaper() *model.OracleCard {
	return creatureCard(face("Adept Watershaper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You(),
					Where: func(_ model.View, o model.Object) bool { return o.Tapped },
				}},
				Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
			}},
		},
	}))
}
