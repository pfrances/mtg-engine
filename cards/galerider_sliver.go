package cards

import "mtg-engine/model"

// Sliver creatures you control have flying.
func galeriderSliver() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Galerider Sliver", ManaCost: cost(0, model.ColorBlue), Oracle: "Sliver creatures you control have flying.",
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Sliver"), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Sliver"), Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}},
			}},
		},
	})
}
