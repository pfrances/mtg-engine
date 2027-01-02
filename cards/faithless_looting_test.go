package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestFaithlessLootingDrawsTwoDiscardsTwoAndFlashesBack checks "Draw two cards, then discard two cards." and "Flashback {2}{R}".
func TestFaithlessLootingDrawsTwoDiscardsTwoAndFlashesBack(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Faithless Looting"}, permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain")...))

	mustCastFromHandAndResolve(t, g)
	mustCastWithFlashback(t, g, "Faithless Looting", engine.CastChoices{})

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
	if got := len(g.Graveyard(0)); got != 4 {
		t.Errorf("Graveyard(0) = %q, want the four cards discarded, Faithless Looting exiled", names(g, g.Graveyard(0)))
	}
}
