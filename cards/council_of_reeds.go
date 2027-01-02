package cards

import "mtg-engine/model"

func councilOfReeds() *model.OracleCard {
	return creatureCard(face("Council of Reeds", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: youControl(creature())},
				Mod:   model.LegendRuleDoesntApply{},
			}}}},
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokenCopies(ctx.Source(), nil) })).Paragraph(2),
		},
	}))
}
