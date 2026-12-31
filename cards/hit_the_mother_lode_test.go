package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestHitTheMotherLodeMakesTreasuresOfTheDifference checks "Discover 10. If the discovered card's mana value is less than 10, create a number of tapped Treasure
// tokens equal to the difference": nothing is discovered in a library of lands, so none is created.
func TestHitTheMotherLodeMakesTreasuresOfTheDifference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		library   []string
		treasures int
	}{
		{name: "a_card_of_mana_value_two", library: []string{"Forest", "Grizzly Bears", "Forest"}, treasures: 8},
		{name: "a_library_of_lands", library: []string{"Forest", "Forest"}, treasures: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Hit the Mother Lode"}, lands("Mountain", 7)...)
			s.Players[0].Library = engine.NewLibrary(tc.library...)
			g := mustGameChoosingAt(t, engine.DefaultChooser{}, s)

			mustCastFromHandAndResolve(t, g)

			if got := countNamed(g, 0, "Treasure Token"); got != tc.treasures {
				t.Fatalf("Treasure tokens = %d, want %d", got, tc.treasures)
			}
			for i, name := range names(g, g.Permanents(0)) {
				if id := g.Permanents(0)[i]; name == "Treasure Token" && !mustObject(t, g, id).Tapped {
					t.Errorf("Treasure token %d is untapped, want tapped", id)
				}
			}
		})
	}
}
