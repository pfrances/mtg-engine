package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// genericCostWith returns the generic mana player 0 pays to cast the card, in their main phase with the permanents on the battlefield.
func genericCostWith(t *testing.T, card string, permanents ...engine.Permanent) int {
	t.Helper()

	g := mustGameAt(t, mainPhase([]string{card}, permanents...))
	total, err := g.CastCost(0, g.Hand(0)[0], engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(0, %s) returned unexpected error: %v", card, err)
	}
	return total.Cost.Mana.Generic
}
