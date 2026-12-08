package cards

import "mtg-engine/model"

// Each other Human you control gets +1/+0 and has ward {1}.
func coppercoatVanguard() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Coppercoat Vanguard", ManaCost: cost(1, white), Subtypes: model.ListOf(human, "Soldier"), Power: 2, Toughness: 2,
		Oracle: "Each other Human you control gets +1/+0 and has ward {1}. (Whenever it becomes the target of a spell or ability an opponent controls, counter it unless that player pays {1}.)",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(model.ObjectFilter{Subtypes: model.ListOf(human)}))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1}}, model.GrantAbility{Ability: model.Ward(cost(1))}},
			}},
		},
	})
}
