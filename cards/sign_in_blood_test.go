package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestSignInBloodHasTargetPlayerDrawTwoAndLoseTwo checks "Target player draws two cards and loses 2 life.".
func TestSignInBloodHasTargetPlayerDrawTwoAndLoseTwo(t *testing.T) {
	t.Parallel()

	s := threePlayers(swamps(2)...)
	s.Players[0].Hand = []string{"Sign in Blood"}
	g := mustGameAt(t, s)

	mustCast(t, g, "Sign in Blood", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := len(g.Hand(1)); got != 2 {
		t.Errorf("player 1 has %d cards in hand, want 2", got)
	}
	if got := len(g.Hand(2)); got != 0 {
		t.Errorf("player 2 has %d cards in hand, want none", got)
	}
	if got, want := lifeOfEach(g), []int{20, 18, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
