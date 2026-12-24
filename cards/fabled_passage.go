package cards

import "mtg-engine/model"

func fabledPassage() *model.OracleCard {
	return fetchLand("Fabled Passage", func(ctx model.Ctx) {
		put := searchesForABasicLand(ctx, ctx.You(), true)
		if len(ctx.Permanents(youControl(land()))) >= 4 {
			ctx.Untap(put...)
		}
	})
}
