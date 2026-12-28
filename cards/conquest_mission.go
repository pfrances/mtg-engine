package cards

import "mtg-engine/model"

func conquestMission() *model.OracleCard {
	return model.Permanent(face("Conquest Mission", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(nontoken(youControl(artifact())))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindQuest, 1, ctx.Source())
				n := 1
				if ctx.Object(ctx.Source()).Counters.Of(model.CounterKindQuest) >= 6 {
					n = 2
				}
				ctx.CreateTokens(borgToken(), n)
			})).Paragraph(1),
		},
	}))
}
