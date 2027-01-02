package cards

import "mtg-engine/model"

func helmutZemoMastermind() *model.OracleCard {
	withinHisPower := where(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}, func(v model.View, o model.Object) bool { return o.ManaValue() <= v.Object(v.Source()).Power })
	return creatureCard(face("Helmut Zemo, Mastermind", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(withinHisPower)), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, card := range targets {
					if ctx.MayCastExilingInstead(card) {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
					}
				}
			})).Paragraph(1),
		},
	}))
}
