package cards

import "mtg-engine/model"

func monologueTax() *model.OracleCard {
	return model.Permanent(face("Monologue Tax", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.CastNth(model.AnOpponent(), 2, model.ObjectFilter{}), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(1),
		},
	}))
}
