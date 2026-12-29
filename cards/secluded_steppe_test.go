package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestSecludedSteppeEntersTappedAndAddsWhite checks "This land enters tapped." and "{T}: Add {W}.".
func TestSecludedSteppeEntersTappedAndAddsWhite(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Secluded Steppe"}))
	mustPlayLandAndResolve(t, g)
	if !mustPermanentNamed(t, g, 0, "Secluded Steppe").Tapped {
		t.Error("Secluded Steppe is untapped, want it tapped")
	}

	g = mustGameAt(t, mainPhase([]string{"Segovian Angel"}, permanentsNamed("Secluded Steppe")...))
	mustCastAndResolve(t, g, "Segovian Angel")
	if got := countNamed(g, 0, "Segovian Angel"); got != 1 {
		t.Errorf("player 0 controls %d Segovian Angels, want the one Secluded Steppe paid for", got)
	}
}

// TestSecludedSteppeCyclesForOneWhite checks "Cycling {W}".
func TestSecludedSteppeCyclesForOneWhite(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Secluded Steppe"}, permanentsNamed("Plains")...))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Secluded Steppe"}) {
		t.Errorf("Graveyard(0) = %q, want Secluded Steppe", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the card drawn", got)
	}
}
