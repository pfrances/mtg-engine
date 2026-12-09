package cards

import "mtg-engine/model"

// Enchant creature
// You control enchanted creature.
func controlMagic() *model.OracleCard {
	return model.Permanent(face("Control Magic", model.CopiableValues{
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GainControl{}},
			}},
		},
	}))
}
