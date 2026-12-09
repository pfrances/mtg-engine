package cards

import "mtg-engine/model"

// Equipped creature has haste and shroud.
// Equip {0}.
func lightningGreaves() *model.OracleCard {
	return model.Permanent(face("Lightning Greaves", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste, model.KeywordShroud)}}}},
			model.Equip(model.Cost{}),
		},
	}))
}
