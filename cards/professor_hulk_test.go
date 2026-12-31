package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestProfessorHulkDrawsAsManyAsTheDamageItDeals checks "Whenever Professor Hulk deals combat damage to a player, draw that many cards.".
func TestProfessorHulkDrawsAsManyAsTheDamageItDeals(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Professor Hulk")...)
	s.Players[0].Library = engine.NewLibrary(slices.Repeat([]string{"Forest"}, 8)...)
	g := mustGameAt(t, s)

	mustAttackWith(t, g, []string{"Professor Hulk"}, []model.PlayerID{1})

	if got := [2]int{lifeOfEach(g)[1], handSize(g)}; got != [2]int{14, 6} {
		t.Errorf("opponent's life and cards in hand = %v, want [14 6]", got)
	}
}
