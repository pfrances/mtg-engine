package cards

import "mtg-engine/model"

// Equipped creature has hexproof and haste.
// Equip {1}.
func swiftfootBoots() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Swiftfoot Boots", ManaCost: mana(2),
		Oracle: "Equipped creature has hexproof and haste. (It can't be the target of spells or abilities your opponents control. It can attack and {T} no matter when it came under your control.)\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Statics:   model.Statics{Layered: []model.Continuous{{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof, model.KeywordHaste)}}}}},
		Activated: []model.ActivatedAbility{model.Equip(model.Cost{Mana: mana(1)})},
	})
}
