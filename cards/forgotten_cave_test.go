package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestForgottenCaveEntersTapped checks "This land enters tapped.".
func TestForgottenCaveEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Forgotten Cave"}))

	mustPlayLandAndResolve(t, g)

	if !mustPermanentNamed(t, g, 0, "Forgotten Cave").Tapped {
		t.Error("Forgotten Cave is untapped, want it tapped")
	}
}

// TestForgottenCaveAddsRed checks "{T}: Add {R}.".
func TestForgottenCaveAddsRed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Forgotten Cave")...))

	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Forgotten Cave").ID, engine.ManaChoice{Ability: 2}); err != nil {
		t.Fatalf("TapForMana(0, Forgotten Cave) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 1 {
		t.Errorf("Player(0).ManaPool[Red] = %d, want 1", got)
	}
}

// TestForgottenCaveCycles checks "Cycling {R}": an Island doesn't pay it.
func TestForgottenCaveCycles(t *testing.T) {
	t.Parallel()

	short := mustGameAt(t, mainPhase([]string{"Forgotten Cave"}, permanentsNamed("Island")...))
	if err := short.ActivateAbility(0, short.Hand(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(cycling) with an Island returned no error, want the cost unpaid")
	}

	g := mustGameAt(t, mainPhase([]string{"Forgotten Cave"}, permanentsNamed("Mountain")...))
	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Forgotten Cave"}) {
		t.Errorf("Graveyard(0) = %q, want Forgotten Cave", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the card drawn", got)
	}
}
