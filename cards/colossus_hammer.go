package cards

import "mtg-engine/model"

// Equipped creature gets +10/+10 and loses flying.
// Equip {8}.
func colossusHammer() *model.OracleCard {
	return model.Permanent(face("Colossus Hammer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 10, Toughness: 10}}, model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
			model.Equip(model.Cost{Mana: mana(8)}),
		},
	}))
}
