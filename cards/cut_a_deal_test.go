package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// cutADealStart is a three-player start in which player 0 holds Cut a Deal with the Plains to cast it.
func cutADealStart(permanents ...engine.Permanent) engine.Start {
	s := threePlayers(with(permanents, "Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Cut a Deal"}
	return s
}

// TestCutADealDrawsForEachOpponentWhoDrew checks "Each opponent draws a card, then you draw a card for each opponent who drew a card this way.".
func TestCutADealDrawsForEachOpponentWhoDrew(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, cutADealStart())

	mustCastAndResolve(t, g, "Cut a Deal")

	for p, want := range []int{2, 1, 1} {
		if got := len(g.Hand(model.PlayerID(p))); got != want {
			t.Errorf("player %d holds %d cards, want %d", p, got, want)
		}
	}
}

// TestCutADealCountsOnlyTheOpponentsWhoDrew checks "who drew a card this way": an opponent with an empty library draws none.
func TestCutADealCountsOnlyTheOpponentsWhoDrew(t *testing.T) {
	t.Parallel()

	s := cutADealStart()
	s.Players[2].Library = engine.Library{}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Cut a Deal")

	if got := handSize(g); got != 1 {
		t.Errorf("player 0 holds %d cards, want 1", got)
	}
}

// TestCutADealCountsAnOpponentWhoDrewTwoOnce checks "for each opponent": one whose draw Alhammarret's Archive doubles counts once.
func TestCutADealCountsAnOpponentWhoDrewTwoOnce(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, cutADealStart(engine.Permanent{Card: "Alhammarret's Archive", Owner: 1, EnteredUnder: 1}))

	mustCastAndResolve(t, g, "Cut a Deal")

	if got := len(g.Hand(1)); got != 2 {
		t.Fatalf("player 1 holds %d cards, want the two the Archive has them draw", got)
	}
	if got := handSize(g); got != 2 {
		t.Errorf("player 0 holds %d cards, want 2", got)
	}
}
