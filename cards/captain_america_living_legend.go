package cards

import "mtg-engine/model"

func captainAmericaLivingLegend() *model.OracleCard {
	untapThem := func(tapped model.List[model.Tapped]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			for e := range tapped.All {
				ctx.Untap(e.Object)
			}
		})
	}
	return creatureCard(face("Captain America, Living Legend", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.WheneverThat(model.While(duringYourTurn, model.BecomesTappedForTheFirstTime(model.A(creatureYouControl()))), untapThem).Paragraph(2),
		},
	}))
}
