package cards

import "mtg-engine/model"

// Other tapped creatures you control have indestructible.
// (Lorwyn Eclipsed.)
func adeptWatershaper() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Adept Watershaper", ManaCost: cost(2, white),
		Oracle:   "Other tapped creatures you control have indestructible.",
		Subtypes: model.ListOf("Merfolk", "Cleric"), Power: 3, Toughness: 4,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.ControllerYou,
					Where: func(_ model.View, o model.Object) bool { return o.Tapped },
				}},
				Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
			}},
		},
	})
}
