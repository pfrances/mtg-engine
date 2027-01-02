package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrimBackwoodsDrawsForASacrificedCreature checks "{2}{B}{G}, {T}, Sacrifice a creature: Draw a card.".
func TestGrimBackwoodsDrawsForASacrificedCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Grim Backwoods", "Hill Giant", "Swamp", "Forest"), lands("Forest", 2)...)...))

	mustActivate(t, g, "Grim Backwoods", 1, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}})
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
	if countNamed(g, 0, "Hill Giant") != 0 {
		t.Errorf("Hill Giant wasn't sacrificed")
	}
}
