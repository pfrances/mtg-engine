package cards

import "mtg-engine/model"

// Creatures you control get +1/+1.
func gloriousAnthem() *model.OracleCard {
	return model.Permanent(face("Glorious Anthem", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
			}},
		},
	}))
}
