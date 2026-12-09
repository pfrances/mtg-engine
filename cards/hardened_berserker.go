package cards

import "mtg-engine/model"

// Whenever this creature attacks, the next spell you cast this turn costs {1} less to cast.
// (Dragons of Tarkir.)
func hardenedBerserker() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Hardened Berserker", ManaCost: cost(2, red),
		Oracle:   "Whenever this creature attacks, the next spell you cast this turn costs {1} less to cast.",
		Subtypes: model.ListOf(human, "Berserker"), Power: 3, Toughness: 2,
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool { return c.Player == v.You() })}}})
			})).Paragraph(1),
		},
	})
}
