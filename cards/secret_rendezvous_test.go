package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSecretRendezvousDrawsThreeForYouAndTheTargetOpponent checks "You and target opponent each draw three cards.": not the other opponent.
func TestSecretRendezvousDrawsThreeForYouAndTheTargetOpponent(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Secret Rendezvous"}
	g := mustGameAt(t, s)

	mustCast(t, g, "Secret Rendezvous", model.TargetPlayer(2))
	mustResolveStack(t, g)

	for p, want := range []int{3, 0, 3} {
		if got := len(g.Hand(model.PlayerID(p))); got != want {
			t.Errorf("player %d holds %d cards, want %d", p, got, want)
		}
	}
}

// TestSecretRendezvousCannotTargetYou checks "target opponent".
func TestSecretRendezvousCannotTargetYou(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Secret Rendezvous"}
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, mustInHand(t, g, "Secret Rendezvous"), engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err == nil {
		t.Error("CastSpell() at yourself returned no error, want one")
	}
}
