package cards

import "mtg-engine/model"

func thoughtMonitor() *model.OracleCard {
	return creatureCard(face("Thought Monitor", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Cast:     affinityFor(artifact()),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })).Paragraph(3),
		},
	}))
}
