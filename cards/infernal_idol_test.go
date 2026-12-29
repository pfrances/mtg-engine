package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestInfernalIdolIsSacrificedToDrawTwoAndLoseTwo checks "{1}{B}{B}, {T}, Sacrifice this artifact: You draw two cards and lose 2 life.".
func TestInfernalIdolIsSacrificedToDrawTwoAndLoseTwo(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(swamps(3), "Infernal Idol")...))

	mustActivate(t, g, "Infernal Idol", 1, engine.CastChoices{})
	mustResolveStack(t, g)

	if got := handSize(g); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2", got)
	}
	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
	if got := countNamed(g, 0, "Infernal Idol"); got != 0 {
		t.Errorf("player 0 has %d Infernal Idols, want it sacrificed", got)
	}
}

// TestInfernalIdolAddsBlack checks "{T}: Add {B}.".
func TestInfernalIdolAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Infernal Idol")
}
