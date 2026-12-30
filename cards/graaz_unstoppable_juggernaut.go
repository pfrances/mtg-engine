package cards

import "mtg-engine/model"

func graazUnstoppableJuggernaut() *model.OracleCard {
	const juggernaut, wall = "Juggernaut", "Wall"
	juggernauts := model.Matching{Filter: youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(juggernaut)})}
	return creatureCard(face("Graaz, Unstoppable Juggernaut", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: juggernauts, Mod: model.AttacksIfAble{}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: juggernauts, Mod: model.CantBeBlocked{By: model.ObjectFilter{Subtypes: model.ListOf(wall)}}}}}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(creatureYouControl())},
				Mods:    []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 5, Toughness: 3})}, model.AddSubtypes{Subtypes: model.ListOf(juggernaut)}},
			}},
		},
	}))
}
