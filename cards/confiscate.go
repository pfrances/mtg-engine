package cards

import "mtg-engine/model"

// Enchant permanent
// You control enchanted permanent.
func confiscate() *model.OracleCard {
	return model.Permanent(face("Confiscate", model.CopiableValues{
		Enchant: &model.ObjectFilter{}, // any permanent: what an Aura is attached to is on the battlefield (702.5a)
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GainControl{}},
			}},
		},
	}))
}
