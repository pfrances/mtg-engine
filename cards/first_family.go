package cards

import "mtg-engine/model"

func firstFamily() *model.OracleCard {
	return model.Instant(face("First Family", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := 0
				for _, color := range []model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen} {
					permanents := youControl(where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.Colors.Has(color) }))
					if len(ctx.Permanents(permanents)) > 0 || ctx.SpellsCast(model.ObjectFilter{Controller: model.You(), Colors: model.NewColors(color)}) > 0 {
						x++
					}
				}
				ctx.Draw(x, ctx.You())
				ctx.GainLife(x, ctx.You())
			})},
		},
	}))
}
