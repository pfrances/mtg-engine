package cards

import "mtg-engine/model"

func professorHulk() *model.OracleCard {
	return creatureCard(face("Professor Hulk", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				ctx.Draw(combatDamageDealt(dealt), ctx.You())
			})).Paragraph(2),
		},
	}))
}
