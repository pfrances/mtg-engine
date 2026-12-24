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

// mustInHand returns the card of that name in player 0's hand.
func mustInHand(t *testing.T, g *engine.Game, name string) model.ObjectID {
	t.Helper()

	for _, id := range g.Hand(0) {
		if g.Name(id) == name {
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
		for _, id := range g.Permanents(p) {
			if g.Name(id) == name {
				n++
			}
		}
	}
	return n
}
