package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHighMarketGainsOneLifeForASacrificedCreature checks "{T}, Sacrifice a creature: You gain 1 life.".
func TestHighMarketGainsOneLifeForASacrificedCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("High Market", "Hill Giant")...))
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID

	mustActivate(t, g, "High Market", 1, engine.CastChoices{Paid: []model.ObjectID{giant}})
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
	if countNamed(g, 0, "Hill Giant") != 0 {
		t.Errorf("Hill Giant wasn't sacrificed")
	}
}
