package cards

import "mtg-engine/model"

// putTimeCountersAndGainSuspend puts two time counters on each of the exiled cards, which gains suspend if it doesn't have it (702.62a): "exile it with two time
// counters on it. If it doesn't have suspend, it gains suspend.".
func putTimeCountersAndGainSuspend(ctx model.Ctx, cards ...model.ObjectID) {
	for _, card := range cards {
		ctx.PutCounters(model.CounterKindTime, 2, card)
		if !ctx.Object(card).Keywords.Has(model.KeywordSuspend) {
			ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{card}, Mods: model.GainSuspend()})
		}
	}
}
