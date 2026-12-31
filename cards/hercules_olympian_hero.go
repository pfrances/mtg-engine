package cards

import "mtg-engine/model"

func herculesOlympianHero() *model.OracleCard {
	grow := func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) }
	thatMany := func(dealt model.Group[struct{}, int]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			total := 0
			for amount := range dealt.Members.All {
				total += amount
			}
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, total, ctx.Source())
		})
	}
	return creatureCard(face("Hercules, Olympian Hero", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				grow(ctx)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}}})
			})).Paragraph(1),
			model.WheneverThat(thisIsDealtDamageForTheFirstTime(), thatMany).Paragraph(2),
		},
	}))
}
