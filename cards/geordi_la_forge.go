package cards

import "mtg-engine/model"

func geordiLaForge() *model.OracleCard {
	withASpacecraft := youControlA(model.ObjectFilter{Subtypes: model.ListOf("Spacecraft")})
	return creatureCard(face("Geordi La Forge, Innovator", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: where(this(), func(v model.View, _ model.Object) bool { return withASpacecraft(v) })},
				Mod:   model.CantBeBlocked{},
			}}}},
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	}))
}
