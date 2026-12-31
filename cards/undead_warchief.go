package cards

import "mtg-engine/model"

func undeadWarchief() *model.OracleCard {
	return creatureCard(face("Undead Warchief", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(youCastSpellOf(subtypeZombie)))}}}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: youControl(zombieCreature())},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 1})}},
			}},
		},
	}))
}
