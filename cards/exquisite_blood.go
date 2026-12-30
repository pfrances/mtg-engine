package cards

import "mtg-engine/model"

func exquisiteBlood() *model.OracleCard {
	return model.Permanent(face("Exquisite Blood", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.LosesLife(model.AnOpponent()), func(lost model.LostLife) model.Effect {
				return model.Do(func(ctx model.Ctx) { ctx.GainLife(lost.Amount, ctx.You()) })
			}).Paragraph(1),
		},
	}))
}
