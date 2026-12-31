package cards

import "mtg-engine/model"

func tangleweaveArmor() *model.OracleCard {
	return model.Permanent(face("Tangleweave Armor", model.CopiableValues{
		Abilities: []model.Ability{
			livingWeapon().Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					greatest := 0
					for _, commander := range v.Commanders(v.You()) {
						greatest = max(greatest, v.Object(commander).ManaValue())
					}
					return model.PT{Power: greatest, Toughness: greatest}
				})}},
			}},
			model.Equip(model.Cost{Mana: cost(4)}),
		},
	}))
}
