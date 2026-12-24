package cards_test

import (
	"slices"
	"testing"
)

// TestTerminateDestroysATargetCreature checks "Destroy target creature.": it can target no other permanent.
func TestTerminateDestroysATargetCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Terminate", []string{"Swamp", "Mountain"}, opponents("Island", "Grizzly Bears")...))
	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("targets of Terminate = %q, want %q", got, want)
	}

	mustCastAt(t, g, g.Permanents(1)[1])

	if got, want := names(g, g.Permanents(1)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}
