package cards

import "mtg-engine/model"

func sharkTyphoon() *model.OracleCard {
	return model.Permanent(face("Shark Typhoon", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Cast(model.You(), model.A(noncreature())), model.DoThat(func(ctx model.Ctx, casts model.List[model.SpellCast]) {
				for cast := range casts.All {
					ctx.CreateTokens(sharkToken(ctx.Object(cast.Spell).ManaValue()), 1)
				}
			})).Paragraph(1),
			model.Cycling(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1, X: 1}}),
			model.WheneverThat(model.Cycles(model.You(), model.This()), model.DoThat(func(ctx model.Ctx, cycled model.List[model.Cycled]) {
				for c := range cycled.All {
					ctx.CreateTokens(sharkToken(c.X), 1)
				}
			})).Paragraph(3),
		},
	}))
}

// sharkToken is a blue Shark creature token with flying, of the power and toughness given.
func sharkToken(size int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Shark Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Shark"), Power: size, Toughness: size,
		ColorIndicator: model.NewColors(model.ColorBlue), Keywords: keywords(model.KeywordFlying),
	})
}
