package cards

import "mtg-engine/model"

func wallOfOmens() *model.OracleCard {
	return creatureCard(face("Wall of Omens", model.CopiableValues{
		Keywords: keywords(model.KeywordDefender),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	}))
}
