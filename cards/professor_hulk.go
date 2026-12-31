package cards

import "mtg-engine/model"

func professorHulk() *model.OracleCard {
	return creatureCard(face("Professor Hulk", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				n := 0
				for d := range dealt.All {
					n += d.Amount
				}
				ctx.Draw(n, ctx.You())
			})).Paragraph(2),
		},
	}))
}
