package cards

import "mtg-engine/model"

// Enchant creature
// You control enchanted creature.
func controlMagic() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Control Magic", ManaCost: cost(2, blue, blue),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Oracle:  "Enchant creature\nYou control enchanted creature.",
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GainControl{}},
			}},
		},
	})
}
