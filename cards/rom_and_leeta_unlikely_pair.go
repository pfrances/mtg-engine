package cards

import "mtg-engine/model"

func romAndLeetaUnlikelyPair() *model.OracleCard {
	return model.Permanent(face("Rom and Leeta, Unlikely Pair", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokensAs(model.Entering{Tapped: true}, model.TreasureToken(), 2)
			})).Paragraph(1),
		},
	}))
}
