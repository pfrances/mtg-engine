package cards_test

import (
	"testing"
)

// TestAllIsDustHasEachPlayerSacrificeTheirColoredPermanents checks "Each player sacrifices all permanents they control that are one or more colors.".
func TestAllIsDustHasEachPlayerSacrificeTheirColoredPermanents(t *testing.T) {
	t.Parallel()

	permanents := append(lands("Forest", 7), permanentsNamed("Grizzly Bears", "Llanowar Elves", "Sol Ring")...)
	g := mustGameAt(t, mainPhase([]string{"All Is Dust"}, append(permanents, theirs("Hill Giant", "Glorious Anthem", "Silver Myr", "Island")...)...))

	mustCastAndResolve(t, g, "All Is Dust")

	for name, want := range map[string]int{"Grizzly Bears": 0, "Llanowar Elves": 0, "Hill Giant": 0, "Glorious Anthem": 0, "Sol Ring": 1, "Silver Myr": 1, "Island": 1, "Forest": 7} {
		if got := permanentsCount(g, name); got != want {
			t.Errorf("%d %s left, want %d", got, name, want)
		}
	}
}
