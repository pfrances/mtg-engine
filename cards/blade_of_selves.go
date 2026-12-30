package cards

import "mtg-engine/model"

func bladeOfSelves() *model.OracleCard {
	return model.Permanent(face("Blade of Selves", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Myriad()}},
			}},
			model.Equip(model.Cost{Mana: cost(4)}),
		},
	}))
}
