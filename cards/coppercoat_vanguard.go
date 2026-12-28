package cards

import "mtg-engine/model"

func coppercoatVanguard() *model.OracleCard {
	return creatureCard(face("Coppercoat Vanguard", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(model.ObjectFilter{Subtypes: model.ListOf(human)}))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}, model.GrantAbility{Ability: model.Ward(cost(1))}},
			}},
		},
	}))
}
