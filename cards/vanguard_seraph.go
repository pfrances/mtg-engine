package cards

import "mtg-engine/model"

func vanguardSeraph() *model.OracleCard {
	return creatureCard(face("Vanguard Seraph", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.GainsLifeForTheFirstTime(model.You()), model.Do(func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 1) })).Paragraph(2),
		},
	}))
}
