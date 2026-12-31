package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSyphonMindDrawsForEachCardDiscarded checks "Each other player discards a card. You draw a card for each card discarded this way.": you keep your own
// cards, and a player with no card discards none.
func TestSyphonMindDrawsForEachCardDiscarded(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		theirs [2][]string
		want   int // your cards after it, the one kept included
	}{
		"both discard":      {[2][]string{{"Grizzly Bears", "Mind Stone"}, {"Mind Stone"}}, 3},
		"one has no card":   {[2][]string{{"Grizzly Bears", "Mind Stone"}, nil}, 2},
		"neither has cards": {[2][]string{nil, nil}, 1},
	} {
		s := threePlayers(lands("Swamp", 4)...)
		s.Players[0].Hand = []string{"Syphon Mind", "Grizzly Bears"}
		s.Players[1].Hand, s.Players[2].Hand = c.theirs[0], c.theirs[1]
		g := mustGameAt(t, s)

		mustCastAndResolve(t, g, "Syphon Mind")

		if got := handSize(g); got != c.want {
			t.Errorf("%s: your hand has %d cards, want %d", name, got, c.want)
		}
		if got := len(g.Graveyard(0)); got != 1 {
			t.Errorf("%s: your graveyard has %d cards, want Syphon Mind alone", name, got)
		}
		for p, hand := range c.theirs {
			if got, want := len(g.Graveyard(model.PlayerID(p+1))), min(len(hand), 1); got != want {
				t.Errorf("%s: player %d discarded %d cards, want %d", name, p+1, got, want)
			}
		}
	}
}
