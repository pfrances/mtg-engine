package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSoulSnuffersPutsAMinusCounterOnEachCreature checks "When this creature enters, put a -1/-1 counter on each creature.", itself among them.
func TestSoulSnuffersPutsAMinusCounterOnEachCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Soul Snuffers"}, append(lands("Swamp", 4), opponents("Hill Giant")...)...))

	mustCastAndResolve(t, g, "Soul Snuffers")

	for p, name := range []string{"Soul Snuffers", "Hill Giant"} {
		if got := mustPermanentNamed(t, g, model.PlayerID(p), name).Counters.Of(model.CounterKindMinusOneMinusOne); got != 1 {
			t.Errorf("%s has %d -1/-1 counters, want 1", name, got)
		}
	}
}
