package cards_test

import (
	"slices"
	"testing"
)

// TestNecroticHexHasEachPlayerSacrificeSixAndCreatesSixTappedZombies checks "Each player sacrifices six creatures of their choice. You create six tapped 2/2
// black Zombie creature tokens.".
func TestNecroticHexHasEachPlayerSacrificeSixAndCreatesSixTappedZombies(t *testing.T) {
	t.Parallel()

	bears := slices.Repeat([]string{"Grizzly Bears"}, 7)
	g := mustGameAt(t, mainPhase([]string{"Necrotic Hex"}, append(with(swamps(7), bears...), theirs("Hill Giant", "Severed Legion")...)...))

	mustCastAndResolve(t, g, "Necrotic Hex")

	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("player 0 keeps %d Bears, want 1", got)
	}
	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 keeps %d creatures, want none", got)
	}
	if got, want := tappedOf(t, g, "Zombie Token"), slices.Repeat([]bool{true}, 6); !slices.Equal(got, want) {
		t.Errorf("the Zombie tokens are tapped: %v, want %v", got, want)
	}
}
