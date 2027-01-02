package cards

import "mtg-engine/model"

func baneOfProgress() *model.OracleCard {
	return model.Permanent(face("Bane of Progress", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				destroyed := ctx.Destroy(ctx.Permanents(artifactOrEnchantment())...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, len(destroyed), ctx.Source())
			})).Paragraph(1),
		},
	}))
}
