package cards

import "mtg-engine/model"

func unstableMoleculeSuit() *model.OracleCard {
	return model.Permanent(face("Unstable Molecule Suit", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)},
				},
			}},
			model.EquipQuality(model.Cost{Mana: cost(2)}, commander()),
			model.Equip(model.Cost{Mana: cost(4)}),
		},
	}))
}
