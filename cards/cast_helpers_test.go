package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustCast has player 0 cast the card of that name from their hand, with the targets of one instance of the word "target", paying with the lands they control.
func mustCast(t *testing.T, g *engine.Game, name string, targets ...model.Target) {
	t.Helper()

	var choices engine.CastChoices
	if len(targets) > 0 {
		choices.Targets = [][]model.Target{targets}
	}
	if err := g.CastSpell(0, mustInHand(t, g, name), choices); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", name, err)
	}
}

// mustCastAndResolve has player 0 cast the card of that name from their hand, and everyone pass until the stack is empty.
func mustCastAndResolve(t *testing.T, g *engine.Game, name string) {
	t.Helper()

	mustCast(t, g, name)
	mustResolveStack(t, g)
}

// mustPlayLandAndResolve has player 0 play the first card of their hand, a land, and everyone pass until the stack is empty.
func mustPlayLandAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// mustInHand returns the card of that name in player 0's hand.
func mustInHand(t *testing.T, g *engine.Game, name string) model.ObjectID {
	t.Helper()

	for _, id := range g.Hand(0) {
		if mustObject(t, g, id).Name == name {
			return id
		}
	}
	t.Fatalf("Hand(0) = %q, want %s", names(g, g.Hand(0)), name)
	return 0
}

// permanentsCount is how many permanents of that name the players control.
func permanentsCount(g *engine.Game, name string) int {
	n := 0
	for p := range model.PlayerID(g.PlayerCount()) {
		n += countNamed(g, p, name)
	}
	return n
}
