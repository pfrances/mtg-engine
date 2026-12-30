package cards

import "mtg-engine/model"

func mindsEye() *model.OracleCard {
	return model.Permanent(face("Mind's Eye", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Draws(model.AnOpponent()), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(1)) { // "If you do" (118.12)
					drawACard(ctx)
				}
			})).Paragraph(1),
		},
	}))
}
