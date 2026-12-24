package cards_test

import (
	"testing"
)

// TestVindicateDestroysAnyPermanent checks "Destroy target permanent.": a land is one.
func TestVindicateDestroysAnyPermanent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Vindicate", []string{"Plains", "Swamp", "Forest"}, opponents("Island")...))

	mustCastAt(t, g, g.Permanents(1)[0])

	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want none", names(g, got))
	}
}
