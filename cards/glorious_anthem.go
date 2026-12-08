package cards

import "mtg-engine/model"

// Creatures you control get +1/+1.
func gloriousAnthem() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Glorious Anthem", ManaCost: mana(1, model.ColorWhite, model.ColorWhite), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
			}},
		},
	})
}
