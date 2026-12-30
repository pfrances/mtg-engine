package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestLonelySandbarEntersTappedAndAddsBlue checks "This land enters tapped." and "{T}: Add {U}.".
func TestLonelySandbarEntersTappedAndAddsBlue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lonely Sandbar"}))
	mustPlayLandAndResolve(t, g)
	if !mustPermanentNamed(t, g, 0, "Lonely Sandbar").Tapped {
		t.Error("Lonely Sandbar is untapped, want it tapped")
	}

	g = mustGameAt(t, mainPhase([]string{"Opt"}, permanentsNamed("Lonely Sandbar")...))
	if got := mustCastAndCount(t, g); got != 1 {
		t.Errorf("hand after Opt = %d cards, want the one drawn", got)
	}
}

// TestLonelySandbarCycles checks "Cycling {U}": one Forest doesn't pay it.
func TestLonelySandbarCycles(t *testing.T) {
	t.Parallel()

	short := mustGameAt(t, mainPhase([]string{"Lonely Sandbar"}, permanentsNamed("Forest")...))
	if err := short.ActivateAbility(0, short.Hand(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(cycling) with one Forest returned no error, want the cost unpaid")
	}

	g := mustGameAt(t, mainPhase([]string{"Lonely Sandbar"}, permanentsNamed("Island")...))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Lonely Sandbar"}) {
		t.Errorf("Graveyard(0) = %q, want Lonely Sandbar", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the card drawn", got)
	}
}
