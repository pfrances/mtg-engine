package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestBarrenMoorAddsBlack checks "{T}: Add {B}.".
func TestBarrenMoorAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Barren Moor")
}

// TestBarrenMoorCyclesForOneBlack checks "Cycling {B}".
func TestBarrenMoorCyclesForOneBlack(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Barren Moor"}, swamps(1)...))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Barren Moor"}) {
		t.Errorf("Graveyard(0) = %q, want Barren Moor", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the card drawn", got)
	}
}
