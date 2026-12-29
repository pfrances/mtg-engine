package cards

import "mtg-engine/model"

func surrakAndGoreclaw() *model.OracleCard {
	return creatureCard(face("Surrak and Goreclaw", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(creatureYouControl())},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordTrample)}},
			}},
			model.WheneverThat(model.Enters(model.A(another(nontoken(creatureYouControl())))), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, e.Object)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{e.Object}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}}})
			})).Paragraph(3),
		},
	}))
}
