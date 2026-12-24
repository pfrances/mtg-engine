package cards

import "mtg-engine/model"

func coldBloodedCrew() *model.OracleCard {
	power2OrLess := where(creature(), func(_ model.View, o model.Object) bool { return o.Power <= 2 })
	return creatureCard(face("Cold-Blooded Crew", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, target)
				}
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: power2OrLess}}}}},
			model.Typecycling(model.Cost{Mana: model.ManaCost{Generic: 2}}, basicLand()),
		},
	}))
}
