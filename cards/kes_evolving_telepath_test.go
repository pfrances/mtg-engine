package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKesDrawsForEachTimeCounterAndIsSacrificedAtNine checks "At the beginning of your end step, put a time counter on Kes, then draw X cards, where X is the number of time
// counters on her. Then if she has nine or more time counters on her, sacrifice her.".
func TestKesDrawsForEachTimeCounterAndIsSacrificedAtNine(t *testing.T) {
	t.Parallel()

	for before, want := range map[int]struct {
		drawn int
		stays bool
	}{0: {1, true}, 7: {8, true}, 8: {9, false}} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{
				{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island")},
				{Life: 20},
			},
			Battlefield: []engine.Permanent{{Card: "Kes, Evolving Telepath", Counters: model.CountersOf(model.CounterKindTime, before)}},
		})

		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != want.drawn {
			t.Errorf("with %d time counters before, len(Hand(0)) = %d, want %d", before, got, want.drawn)
		}
		if got := len(g.Permanents(0)) == 1; got != want.stays {
			t.Errorf("with %d time counters before, Kes stays = %t, want %t", before, got, want.stays)
		}
	}
}
