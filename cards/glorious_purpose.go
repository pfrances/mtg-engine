package cards

import "mtg-engine/model"

func gloriousPurpose() *model.OracleCard {
	return model.Permanent(face("Glorious Purpose", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Connives(model.A(creatureYouControl())), model.DoThat(func(ctx model.Ctx, connived model.List[model.Connived]) {
				e, _ := connived.First()
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, e.Object)
				ctx.PutCounters(model.CounterKindPlan, 1, ctx.Source())
			})).Paragraph(1),
			model.Whenever(model.NthCounterPutOnThis(6, model.CounterKindPlan), model.Do(carryOutThePlan)).Paragraph(2),
		},
	}))
}

// carryOutThePlan is "sacrifice it. If you do, exile the top four cards of your library. You may cast any number of spells from among them without paying their mana costs.
// Put the rest into your hand.".
func carryOutThePlan(ctx model.Ctx) {
	if len(ctx.SacrificeChosen(1, this(), ctx.You())) == 0 { // "If you do" (118.12)
		return
	}
	exiled := model.Became(ctx.ExileTop(4, ctx.You()))
	for ctx.MayCastOneWithoutPaying(exiled, model.AnySpell, model.AtLeast(0)) { // one spell at a time, until none is chosen
	}
	ctx.PutIntoHand(exiled...) // the rest: each one cast is no longer that object (400.7)
}
