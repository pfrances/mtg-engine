package cards

import "mtg-engine/model"

func angelicSleuth() *model.OracleCard {
	hadCounters := func(v model.View, left model.List[model.LeftZone]) bool {
		e, _ := left.First()
		return !v.Object(e.Object).Counters.IsZero()
	}
	return creatureCard(face("Angelic Sleuth", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.LeavesTheBattlefield(model.A(another(youControl(model.ObjectFilter{})))).If(hadCounters), model.Do(investigate)).Paragraph(2),
		},
	}))
}
