package cards

import "mtg-engine/model"

// Sliver creatures you control have flying.
func galeriderSliver() *model.OracleCard {
	return model.Permanent(face("Galerider Sliver", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Sliver"), Controller: model.You()}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}},
			}},
		},
	}))
}
