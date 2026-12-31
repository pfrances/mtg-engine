package cards

import "mtg-engine/model"

func baronStruckerHYDRAOverlord() *model.OracleCard {
	anotherVillain := another(youControl(model.ObjectFilter{Subtypes: model.ListOf(subtypeVillain)}))
	return creatureCard(face("Baron Strucker, HYDRA Overlord", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(youCastSpellOf(subtypeVillain)))}}}},
			model.WheneverThat(model.Enters(model.A(anotherVillain)), func(entered model.List[model.EnteredZone]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if villain, ok := entered.First(); ok {
						ctx.Connive(1, villain.Object)
					}
				}).MayOnceEachTurn(model.Purpose{Action: model.ActionDraw}, always)
			}).Paragraph(2),
		},
	}))
}
