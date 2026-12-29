package cards

import "mtg-engine/model"

func hulkingRaptor() *model.OracleCard {
	return creatureCard(face("Hulking Raptor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepPrecombatMain), model.Do(func(ctx model.Ctx) {
				ctx.AddMana(ctx.You(), model.Mana{green: 2}, model.ManaTerms{})
			})).Paragraph(2),
		},
	}))
}
