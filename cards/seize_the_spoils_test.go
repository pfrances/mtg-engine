package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSeizeTheSpoilsAndBigScoreDiscardACardForCardsAndTreasures checks "As an additional cost to cast this spell, discard a card. Draw two cards and create a Treasure token."
// of Seize the Spoils, and Big Score's two Treasure tokens.
func TestSeizeTheSpoilsAndBigScoreDiscardACardForCardsAndTreasures(t *testing.T) {
	t.Parallel()

	for spell, treasures := range map[string]int{"Seize the Spoils": 1, "Big Score": 2} {
		t.Run(spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{spell, "Hill Giant"}, permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain")...))

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err != nil {
				t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", spell, err)
			}
			mustResolveStack(t, g)

			if got := len(g.Hand(0)); got != 2 {
				t.Errorf("len(Hand(0)) = %d, want 2", got)
			}
			if got, want := names(g, g.Graveyard(0)), []string{"Hill Giant", spell}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q", got, want)
			}
			if got := countNamed(g, 0, "Treasure Token"); got != treasures {
				t.Errorf("Permanents(0) has %d Treasures, want %d", got, treasures)
			}
		})
	}
}
