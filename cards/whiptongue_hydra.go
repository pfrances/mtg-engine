package cards

import "mtg-engine/model"

func whiptongueHydra() *model.OracleCard {
	flyer := creature()
	flyer.Keywords = keywords(model.KeywordFlying)
	return creatureCard(face("Whiptongue Hydra", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				destroyed := ctx.Destroy(ctx.Permanents(flyer)...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, len(destroyed), ctx.Source())
			})).Paragraph(2),
		},
	}))
}
