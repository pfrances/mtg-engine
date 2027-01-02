package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWaveGoodbyeReturnsEachCreatureWithoutAPlusCounter checks "Return each creature without a +1/+1 counter on it to its owner's hand.", yours too.
func TestWaveGoodbyeReturnsEachCreatureWithoutAPlusCounter(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Wave Goodbye"}, append(permanentsNamed("Island", "Island", "Island", "Island", "Serra Angel"), opponents("Hill Giant", "Sol Ring")...)...)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)})
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Wave Goodbye")

	if got, want := names(g, g.Hand(0)), []string{"Serra Angel"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Hand(1) = %q, want %q", got, want)
	}
	if countNamed(g, 0, "Grizzly Bears") != 1 {
		t.Errorf("Grizzly Bears, which has a +1/+1 counter, left")
	}
}
