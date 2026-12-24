package cards

import "mtg-engine/model"

func planetKiller() *model.OracleCard {
	grow := model.DoThat(func(ctx model.Ctx, damages model.List[model.CombatDamage]) {
		damage, ok := damages.First()
		if !ok {
			return
		}
		if p, ok := damage.To.Player(); ok {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, len(ctx.Permanents(controlledBy(p, land()))), ctx.Source())
		}
	})
	return creatureCard(face("Planet Killer", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.AttacksIfAble{}}}}},
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), grow).Paragraph(3),
		},
	}))
}
