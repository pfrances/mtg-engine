package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRemoteIsleEntersTappedAndAddsBlue checks "This land enters tapped." and "{T}: Add {U}.".
func TestRemoteIsleEntersTappedAndAddsBlue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Remote Isle"}))
	mustPlayLandAndResolve(t, g)
	if !mustPermanentNamed(t, g, 0, "Remote Isle").Tapped {
		t.Error("Remote Isle is untapped, want it tapped")
	}

	g = mustGameAt(t, mainPhase([]string{"Opt"}, permanentsNamed("Remote Isle")...))
	if got := mustCastAndCount(t, g); got != 1 {
		t.Errorf("hand after Opt = %d cards, want the one drawn", got)
	}
}

// TestRemoteIsleCycles checks "Cycling {2}": one Forest doesn't pay it.
func TestRemoteIsleCycles(t *testing.T) {
	t.Parallel()

	short := mustGameAt(t, mainPhase([]string{"Remote Isle"}, permanentsNamed("Forest")...))
	if err := short.ActivateAbility(0, short.Hand(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(cycling) with one Forest returned no error, want the cost unpaid")
	}

	g := mustGameAt(t, mainPhase([]string{"Remote Isle"}, permanentsNamed("Forest", "Forest")...))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Remote Isle"}) {
		t.Errorf("Graveyard(0) = %q, want Remote Isle", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the card drawn", got)
	}
}
