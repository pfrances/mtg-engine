package cards

import "mtg-engine/model"

func nornsChoirmaster() *model.OracleCard {
	// "Enters or attacks" is two trigger events, so two abilities of one paragraph (603.2).
	proliferate := model.Do(func(ctx model.Ctx) { ctx.Proliferate() })
	return creatureCard(face("Norn's Choirmaster", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(commanderYouControl())), proliferate).Paragraph(2),
			model.Whenever(model.Attacks(model.A(commanderYouControl())), proliferate).Paragraph(2),
		},
	}))
}
