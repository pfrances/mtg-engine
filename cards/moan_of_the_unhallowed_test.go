package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestMoanOfTheUnhallowedCreatesTwoZombiesAndAgainWithFlashback checks "Create two 2/2 black Zombie creature tokens." and "Flashback {5}{B}{B}".
func TestMoanOfTheUnhallowedCreatesTwoZombiesAndAgainWithFlashback(t *testing.T) {
	t.Parallel()

	lands := []string{"Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp"}
	g := mustGameAt(t, mainPhase([]string{"Moan of the Unhallowed"}, permanentsNamed(lands...)...))

	mustCastAndResolve(t, g, "Moan of the Unhallowed")

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Fatalf("player 0 has %d Zombie tokens, want 2", got)
	}

	mustCastWithFlashback(t, g, "Moan of the Unhallowed", engine.CastChoices{})

	if got := countNamed(g, 0, "Zombie Token"); got != 4 {
		t.Errorf("player 0 has %d Zombie tokens after its flashback, want 4", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Moan of the Unhallowed"}) {
		t.Errorf("Exile() = %q, want Moan of the Unhallowed", got)
	}
}
