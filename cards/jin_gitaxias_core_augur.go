package cards

import "mtg-engine/model"

func jinGitaxiasCoreAugur() *model.OracleCard {
	return creatureCard(face("Jin-Gitaxias, Core Augur", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.Draw(7, ctx.You()) })).Paragraph(2),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ModifyMaximumHandSize{Players: model.AnOpponent(), By: -7}}}}},
		},
	}))
}
