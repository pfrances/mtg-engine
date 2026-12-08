package cards

import "mtg-engine/model"

// Equipped creature gets +10/+10 and loses flying.
// Equip {8}.
func colossusHammer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Colossus Hammer", ManaCost: mana(1),
		Oracle: "Equipped creature gets +10/+10 and loses flying.\nEquip {8} ({8}: Attach to target creature you control. Equip only as a sorcery.)",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 10, Toughness: 10}}, model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
			model.Equip(model.Cost{Mana: mana(8)}),
		},
	})
}
