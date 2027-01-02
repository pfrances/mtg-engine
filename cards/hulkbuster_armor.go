package cards

import "mtg-engine/model"

func hulkbusterArmor() *model.OracleCard {
	return model.Permanent(face("Hulkbuster Armor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.SetPT{PT: model.Fixed(model.PT{Power: 9, Toughness: 9})},
					model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
				},
			}},
			model.EquipQuality(model.Cost{Mana: cost(3)}, model.ObjectFilter{Subtypes: model.ListOf("Hero")}),
			model.Equip(model.Cost{Mana: cost(6)}),
		},
	}))
}
