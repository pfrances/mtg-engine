package cards

import "mtg-engine/model"

func spiritMantle() *model.OracleCard {
	enchanted := model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}
	enchant := creature()
	return model.Permanent(face("Spirit Mantle", model.CopiableValues{
		Enchant: &enchant,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: enchanted, Mods: []model.Mod{
				model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				model.GrantAbility{Ability: model.ProtectionFrom(creature())},
			}}},
		},
	}))
}
