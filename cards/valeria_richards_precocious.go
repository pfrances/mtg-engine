package cards

import "mtg-engine/model"

func valeriaRichardsPrecocious() *model.OracleCard {
	cheaper := func(v model.View, c model.Casting) bool { return youCast(v, c) && noncreatureSpell(v, c) }
	return creatureCard(face("Valeria Richards, Precocious", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(cheaper))}}}},
			model.Whenever(model.CastNth(model.You(), 1, noncreature()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	}))
}
