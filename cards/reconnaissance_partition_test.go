package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestReconnaissancePartitionEntersWithTwoChargeCounters checks "This creature enters with two charge counters on it.".
func TestReconnaissancePartitionEntersWithTwoChargeCounters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Reconnaissance Partition"}}, {Life: 20}},
		Battlefield: permanentsNamed("Island", "Island", "Island", "Island"),
	})

	mustCast(t, g, "Reconnaissance Partition")
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Reconnaissance Partition").Counters.Of(model.CounterKindCharge); got != 2 {
		t.Errorf("charge counters = %d, want 2", got)
	}
}

// TestReconnaissancePartitionRemovesACounterToFetchOrDraw checks "{T}, Remove a counter from this creature: Choose one — Search your library for a basic land card, put it onto the battlefield tapped, then shuffle. / Draw a card.".
func TestReconnaissancePartitionRemovesACounterToFetchOrDraw(t *testing.T) {
	t.Parallel()

	for mode, want := range [...]struct{ hand, forests int }{{0, 1}, {1, 0}} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Reconnaissance Partition", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}},
		})
		partition := mustPermanentNamed(t, g, 0, "Reconnaissance Partition").ID
		choices := engine.CastChoices{Modes: []int{mode}}

		if err := g.ActivateAbility(0, partition, 1, choices); err != nil {
			t.Fatalf("ActivateAbility(0, Reconnaissance Partition, mode %d) returned unexpected error: %v", mode, err)
		}
		mustResolveStack(t, g)

		p := mustPermanentNamed(t, g, 0, "Reconnaissance Partition")
		if !p.Tapped || p.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
			t.Errorf("mode %d: tapped = %t with %d counters, want tapped with none", mode, p.Tapped, p.Counters.Of(model.CounterKindPlusOnePlusOne))
		}
		if got := len(g.Hand(0)); got != want.hand {
			t.Errorf("mode %d: len(Hand(0)) = %d, want %d", mode, got, want.hand)
		}
		var forest []bool
		if want.forests > 0 {
			forest = []bool{true}
		}
		if got := tappedOf(t, g, "Forest"); !slices.Equal(got, forest) {
			t.Errorf("mode %d: tapped Forests = %v, want %v", mode, got, forest)
		}
	}
}
