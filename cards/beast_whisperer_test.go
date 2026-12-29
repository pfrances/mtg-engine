package cards_test

import "testing"

// TestBeastWhispererDrawsAsYouCastACreatureSpell checks "Whenever you cast a creature spell, draw a card.": no other spell draws.
func TestBeastWhispererDrawsAsYouCastACreatureSpell(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{"Grizzly Bears": 1, "Sol Ring": 0} {
		g := mustGameAt(t, mainPhase([]string{card}, with(forests(2), "Beast Whisperer")...))

		if got := mustCastAndCount(t, g); got != want {
			t.Errorf("hand after casting %s = %d cards, want %d", card, got, want)
		}
	}
}

// TestBeastWhispererDrawsNothingForAnOpponentsSpell checks "Whenever you cast".
func TestBeastWhispererDrawsNothingForAnOpponentsSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Hill Giant", []string{"Mountain", "Mountain", "Mountain", "Mountain"}, "Beast Whisperer"))

	mustOpponentCastAndResolve(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
