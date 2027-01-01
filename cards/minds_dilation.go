package cards

import "mtg-engine/model"

func mindsDilation() *model.OracleCard {
	return model.Permanent(face("Mind's Dilation", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.CastNth(model.AnOpponent(), 1, model.ObjectFilter{}), model.DoThat(func(ctx model.Ctx, casts model.List[model.SpellCast]) {
				cast, _ := casts.First()
				for _, card := range model.Became(ctx.ExileTop(1, ctx.Object(cast.Spell).Controller)) {
					if !ctx.Object(card).Types.Has(model.CardTypeLand) {
						ctx.MayCastWithoutPaying(card, model.AtLeast(0))
					}
				}
			})).Paragraph(1),
		},
	}))
}
