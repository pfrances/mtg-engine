package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestArmyOfTheDamnedCreatesThirteenTappedZombiesAndAgainWithFlashback checks "Create thirteen tapped 2/2 black Zombie creature tokens." and
// "Flashback {7}{B}{B}{B}".
func TestArmyOfTheDamnedCreatesThirteenTappedZombiesAndAgainWithFlashback(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Army of the Damned"}, swamps(18)...))

	mustCastAndResolve(t, g, "Army of the Damned")

	if got, want := tappedOf(t, g, "Zombie Token"), slices.Repeat([]bool{true}, 13); !slices.Equal(got, want) {
		t.Fatalf("the Zombie tokens are tapped: %v, want %v", got, want)
	}

	mustCastWithFlashback(t, g, "Army of the Damned", engine.CastChoices{})

	if got := countNamed(g, 0, "Zombie Token"); got != 26 {
		t.Errorf("player 0 has %d Zombie tokens after its flashback, want 26", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Army of the Damned"}) {
		t.Errorf("Exile() = %q, want Army of the Damned", got)
	}
}
