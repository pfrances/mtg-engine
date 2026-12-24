package cards

import "mtg-engine/model"

// enterprise is the name of Starship Enterprise, which Captain Kirk seeks.
const enterprise = "Starship Enterprise"

func starshipEnterprise() *model.OracleCard {
	drawThatMany := model.WheneverThat(model.DealCombatDamage(model.A(this()), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			for d := range dealt.All {
				ctx.Draw(d.Amount, ctx.You())
			}
		})
	}).Paragraph(4)
	return model.Permanent(face(enterprise, model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindCharge, 4, ctx.Source()) })).Paragraph(1),
			model.Station(),
		}, model.Stations(
			model.StationSymbol{N: 16, Keywords: model.NewKeywordSet(model.KeywordFlying), PT: ptBox(enterprise), Abilities: []model.Ability{drawThatMany}},
		)...),
	}))
}
