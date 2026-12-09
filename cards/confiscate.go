package cards

import "mtg-engine/model"

// Enchant permanent
// You control enchanted permanent.
func confiscate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Confiscate", ManaCost: cost(4, blue, blue),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Oracle:  "Enchant permanent\nYou control enchanted permanent.",
		Enchant: &model.ObjectFilter{}, // any permanent: what an Aura is attached to is on the battlefield (702.5a)
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GainControl{}},
			}},
		},
	})
}
