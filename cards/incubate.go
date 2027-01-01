package cards

import "mtg-engine/model"

// incubate is "incubate N" (701.53a): create an Incubator token that enters the battlefield with N +1/+1 counters on it.
func incubate(ctx model.Ctx, n int) {
	ctx.CreateTokensAs(model.Entering{Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, n)}, model.IncubatorToken(), 1)
}
