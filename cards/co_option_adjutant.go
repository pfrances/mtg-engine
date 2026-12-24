package cards

import "mtg-engine/model"

func coOptionAdjutant() *model.OracleCard {
	draws := model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }))
	return creatureCard(face("Co-Option Adjutant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.GrantAbility{Ability: draws}},
			}},
		},
	}))
}
