package cards

import "mtg-engine/model"

func captainAmericaTeamLeader() *model.OracleCard {
	return creatureCard(face("Captain America, Team Leader", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(another(youControl(hero())))), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				gainUntilEndOfTurn(ctx, model.KeywordVigilance, e.Object)
				gainUntilEndOfTurn(ctx, model.KeywordHaste, e.Object)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, e.Object)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
		},
	}))
}
