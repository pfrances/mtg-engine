package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestBlasphemousActCostsOneLessForEachCreature checks "This spell costs {1} less to cast for each creature on the battlefield.":
// those of every player count, and the {R} stays (601.2f).
func TestBlasphemousActCostsOneLessForEachCreature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                   string
		yours, theirs, generic int
	}{
		{name: "no_creature", generic: 8},
		{name: "creatures_of_both_players", yours: 2, theirs: 1, generic: 5},
		{name: "more_creatures_than_generic_mana", yours: 6, theirs: 6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := lands("Grizzly Bears", tc.yours)
			for range tc.theirs {
				permanents = append(permanents, opponents("Grizzly Bears")...)
			}
			g := mustGameAt(t, spellStart("Blasphemous Act", nil, permanents...))

			total, err := g.CastCost(0, g.Hand(0)[0], engine.CastChoices{})
			if err != nil {
				t.Fatalf("CastCost(0, Blasphemous Act) returned unexpected error: %v", err)
			}
			if got := total.Cost.Mana; got.Generic != tc.generic || got.ManaValue() != tc.generic+1 {
				t.Errorf("cost = %+v, want {%d}{R}", got, tc.generic)
			}
		})
	}
}

// TestBlasphemousActDealsThirteenDamageToEachCreature checks "Blasphemous Act deals 13 damage to each creature.": no player.
func TestBlasphemousActDealsThirteenDamageToEachCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Blasphemous Act", []string{"Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"},
		append(opponents("Serra Angel"), engine.Permanent{Card: "Craw Giant"})...))

	mustCastAndResolve(t, g, "Blasphemous Act")

	if got := len(g.Permanents(0)) + len(g.Permanents(1)); got != 7 {
		t.Errorf("there are %d permanents, want the 7 lands", got)
	}
	if got, want := lifeOfEach(g), []int{20, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
