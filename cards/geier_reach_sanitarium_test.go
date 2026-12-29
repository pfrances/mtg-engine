package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGeierReachSanitariumAddsColorless checks "{T}: Add {C}.".
func TestGeierReachSanitariumAddsColorless(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Sol Ring"}, permanentsNamed("Geier Reach Sanitarium")...))

	mustCast(t, g, "Sol Ring")
}

// TestGeierReachSanitariumHasEachPlayerDrawThenDiscard checks "{2}, {T}: Each player draws a card, then discards a card.".
func TestGeierReachSanitariumHasEachPlayerDrawThenDiscard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, threePlayers(with(swamps(2), "Geier Reach Sanitarium")...))

	mustActivate(t, g, "Geier Reach Sanitarium", 1, engine.CastChoices{})
	mustResolveStack(t, g)

	for _, p := range []model.PlayerID{0, 1, 2} {
		if hand, graveyard := len(g.Hand(p)), len(g.Graveyard(p)); hand != 0 || graveyard != 1 {
			t.Errorf("player %d has %d cards in hand and %d in the graveyard, want 0 and 1", p, hand, graveyard)
		}
	}
}
