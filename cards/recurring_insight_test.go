package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRecurringInsightDrawsAsManyCardsAsTheOpponentHolds checks "Draw cards equal to the number of cards in target opponent's hand.".
func TestRecurringInsightDrawsAsManyCardsAsTheOpponentHolds(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Recurring Insight"}, lands("Island", 6)...)
	s.Players[1].Hand = []string{"Opt", "Opt", "Opt"}
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err == nil {
		t.Fatal("CastSpell targeting yourself returned no error")
	}
	mustCast(t, g, "Recurring Insight", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := handSize(g); got != 3 {
		t.Errorf("cards in hand = %d, want 3", got)
	}
}
