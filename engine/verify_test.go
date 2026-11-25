package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVerifyTellsWhatIsntDeterministic checks that a game that is verified tells of an effect that comes to something else as it is done again, as it keeps a state of its own,
// and of no other.
func TestVerifyTellsWhatIsntDeterministic(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	tests := []struct {
		name   string
		effect func(ctx model.Ctx, n int) // given how many times it was run
		want   bool
	}{
		{name: "nothing_kept", effect: func(ctx model.Ctx, _ int) { ctx.GainLife(len(ctx.Permanents(creatures)), ctx.You()) }},
		{name: "nothing_done_of_it", effect: func(ctx model.Ctx, n int) { ctx.GainLife(min(n, 1), ctx.You()) }},
		{name: "amount", effect: func(ctx model.Ctx, n int) { ctx.GainLife(n, ctx.You()) }, want: true},
		{name: "object", effect: func(ctx model.Ctx, n int) { ctx.Destroy(ctx.Permanents(creatures)[n%2]) }, want: true},
		{name: "counters", effect: func(ctx model.Ctx, n int) {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, n, ctx.Permanents(creatures)[0])
		}, want: true},
		{name: "options", effect: func(ctx model.Ctx, n int) { ctx.Choose(ctx.You(), model.Purpose{}, ctx.Permanents(creatures)[n%2:]) }, want: true},
		{name: "choice", effect: func(ctx model.Ctx, n int) {
			if n%2 == 0 {
				ctx.May(ctx.You(), model.Purpose{})
			}
		}, want: true},
		{name: "trigger", effect: func(ctx model.Ctx, n int) {
			if n%2 == 0 {
				ctx.Reflexive("when you do", destroyOrGain())
			}
		}, want: true},
		{name: "order", effect: func(ctx model.Ctx, n int) {
			ids := ctx.Hand(ctx.You(), model.ObjectFilter{})
			if n%2 == 0 {
				slices.Reverse(ids)
			}
			ctx.PutOntoBattlefield(ids...)
		}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			n := 0
			var told error
			cfg := testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) {
				n++
				tc.effect(ctx, n)
			})))
			cfg.Verify = func(err error) { told = err }
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			for p := range engine.PlayerID(2) {
				engine.PutOntoBattlefield(g, p, "Grizzly Bears")
				engine.PutOntoBattlefield(g, p, "Hill Giant")
			}
			engine.PutInHand(g, 0, "Sol Ring", "Forest")
			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})

			passAll(g)

			if got := errors.Is(told, engine.ErrNotDeterministic); got != tc.want {
				t.Errorf("told %v, want an error %t", told, tc.want)
			}
		})
	}
}
