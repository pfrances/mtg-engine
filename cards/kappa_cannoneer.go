package cards

import "mtg-engine/model"

func kappaCannoneer() *model.OracleCard {
	artifacts := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}
	return model.Permanent(face("Kappa Cannoneer", model.CopiableValues{
		Keywords: keywords(model.KeywordImprovise),
		Abilities: []model.Ability{
			model.Ward(cost(4)).Paragraph(2),
			// "This creature or another artifact you control" is any artifact you control, as this creature is one.
			model.Whenever(model.Enters(model.A(artifacts)), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{ctx.Source()}, Mod: model.CantBeBlocked{}}}})
			})).Paragraph(3),
		},
	}))
}
