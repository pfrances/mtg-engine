package cards

import "mtg-engine/model"

func hardenedBerserker() *model.OracleCard {
	return creatureCard(face("Hardened Berserker", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool { return c.Player == v.You() })}}})
			})).Paragraph(1),
		},
	}))
}
