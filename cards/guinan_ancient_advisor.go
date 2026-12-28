package cards

import "mtg-engine/model"

func guinanAncientAdvisor() *model.OracleCard {
	return creatureCard(face("Guinan, Ancient Advisor", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				entered := ctx.Permanents(where(creatureYouControl(), func(v model.View, o model.Object) bool { return v.EnteredThisTurn(o.ID) }))
				before := plusOneCounters(ctx, entered)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, entered...)
				if plusOneCounters(ctx, entered)-before >= 2 {
					ctx.Draw(1, ctx.You())
				}
			})},
		},
	}))
}

// plusOneCounters returns how many +1/+1 counters the permanents have in all.
func plusOneCounters(v model.View, ids []model.ObjectID) int {
	n := 0
	for _, id := range ids {
		n += v.Object(id).Counters.Of(model.CounterKindPlusOnePlusOne)
	}
	return n
}
