package cards

import "mtg-engine/model"

// Equipped creature has haste and shroud.
// Equip {0}.
func lightningGreaves() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lightning Greaves", ManaCost: mana(2),
		Oracle: "Equipped creature has haste and shroud. (It can't be the target of spells or abilities.)\nEquip {0}",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste, model.KeywordShroud)}}}},
			model.Equip(model.Cost{}),
		},
	})
}
