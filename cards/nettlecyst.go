package cards

import "mtg-engine/model"

func nettlecyst() *model.OracleCard {
	artifactsAndEnchantments := youControl(artifactOrEnchantment())
	return model.Permanent(face("Nettlecyst", model.CopiableValues{
		Abilities: []model.Ability{
			livingWeapon().Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := len(v.Permanents(artifactsAndEnchantments))
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
