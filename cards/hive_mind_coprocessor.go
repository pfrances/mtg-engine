package cards

import "mtg-engine/model"

func hiveMindCoprocessor() *model.OracleCard {
	draws := model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) {
		if ctx.MayPayLife(ctx.You(), 1) {
			ctx.Draw(1, ctx.You())
		}
	}))
	return creatureCard(face("Hive Mind Coprocessor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.GrantAbility{Ability: draws}},
			}},
		},
	}))
}
