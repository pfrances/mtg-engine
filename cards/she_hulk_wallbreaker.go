package cards

import "mtg-engine/model"

func sheHulkWallbreaker() *model.OracleCard {
	return creatureCard(face("She-Hulk, Wallbreaker", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(hero()))},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordTrample)}},
			}},
			model.WheneverThat(model.BecomesBlocked(model.A(youControl(hero()))), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				block, _ := blocks.First()
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, len(ctx.Blockers(block.Attacker)), block.Attacker)
			})).Paragraph(3),
		},
	}))
}
