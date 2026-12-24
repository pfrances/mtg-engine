package cards

import "mtg-engine/model"

func supplementationNode() *model.OracleCard {
	grows := model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) {
		ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
	}))
	return creatureCard(face("Supplementation Node", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.GrantAbility{Ability: grows}},
			}},
		},
	}))
}
