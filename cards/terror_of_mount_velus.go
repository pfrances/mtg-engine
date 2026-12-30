package cards

import "mtg-engine/model"

func terrorOfMountVelus() *model.OracleCard {
	return creatureCard(face("Terror of Mount Velus", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordDoubleStrike),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				gainUntilEndOfTurn(ctx, model.KeywordDoubleStrike, ctx.Permanents(creatureYouControl())...)
			})).Paragraph(3),
		},
	}))
}
