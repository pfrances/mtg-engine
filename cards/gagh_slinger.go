package cards

import "mtg-engine/model"

func gaghSlinger() *model.OracleCard {
	discounted := func(v model.View, c model.AnnouncedCasting) bool {
		return c.Player == v.You() && isKlingonOrWarrior(c.Spell)
	}
	return creatureCard(face("Gagh Slinger", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, discounted)}}}},
			model.Whenever(model.Enters(model.A(another(klingonOrWarrior(youControl(model.ObjectFilter{}))))), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(2),
		},
	}))
}
