package cards

import "mtg-engine/model"

func okoyeMightyAndAdored() *model.OracleCard {
	return model.Permanent(face("Okoye, Mighty and Adored", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
				for _, id := range targets {
					thatCreature := where(creature(), func(_ model.View, o model.Object) bool { return o.ID == id })
					ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Attacks(model.A(thatCreature), model.TheMonarch()), model.Do(func(ctx model.Ctx) {
						ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{
							model.AddKeywords{Keywords: keywords(model.KeywordDoubleStrike, model.KeywordTrample)},
						}})
					})))
				}
			})).Paragraph(2),
		},
	}))
}
