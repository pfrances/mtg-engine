package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSkinrenderPutsThreeMinusCountersOnACreature checks "When this creature enters, put three -1/-1 counters on target creature.".
func TestSkinrenderPutsThreeMinusCountersOnACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Skinrender"}, append(lands("Swamp", 4), opponents("Serra Angel")...)...))

	mustCastAndResolve(t, g, "Skinrender")

	if got := mustPermanentNamed(t, g, 1, "Serra Angel").Counters.Of(model.CounterKindMinusOneMinusOne); got != 3 {
		t.Errorf("Serra Angel has %d -1/-1 counters, want 3", got)
	}
}
