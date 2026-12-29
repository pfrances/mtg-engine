package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestGarruksPackleaderDrawsForAnotherCreatureWithPower3OrGreaterEntering checks "Whenever another creature you control with power 3 or greater enters, you may draw a card.":
// its own entering doesn't count.
func TestGarruksPackleaderDrawsForAnotherCreatureWithPower3OrGreaterEntering(t *testing.T) {
	t.Parallel()

	for card, c := range map[string]struct {
		permanents []engine.Permanent
		want       int
	}{
		"Hill Giant":          {with(forests(6), "Garruk's Packleader", "Mountain"), 1},
		"Garruk's Packleader": {forests(6), 0},
	} {
		g := mustGameAt(t, mainPhase([]string{card}, c.permanents...))

		if got := mustCastAndCount(t, g); got != c.want {
			t.Errorf("hand after %s entered = %d cards, want %d", card, got, c.want)
		}
	}
}

// TestGarruksPackleaderSeesNoCreatureOfAnOpponents checks "you control": the Beast token Beast Within creates for an opponent is theirs.
func TestGarruksPackleaderSeesNoCreatureOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Beast Within"}, with(append(forests(3), opponents("Sol Ring")...), "Garruk's Packleader")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Sol Ring").ID)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
