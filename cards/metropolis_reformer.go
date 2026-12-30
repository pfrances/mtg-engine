package cards

import "mtg-engine/model"

func metropolisReformer() *model.OracleCard {
	return creatureCard(face("Metropolis Reformer", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.PlayerKeywords{Players: model.You(), Keywords: keywords(model.KeywordHexproof)}}}}},
			model.WheneverThat(thisIsDealtDamage(), func(dealt model.Group[struct{}, int]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					total := 0
					for amount := range dealt.Members.All {
						total += amount
					}
					ctx.GainLife(total, ctx.You())
				})
			}).Paragraph(3),
		},
	}))
}
