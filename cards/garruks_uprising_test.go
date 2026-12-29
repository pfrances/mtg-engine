package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGarruksUprisingDrawsAsItEntersAndAsAPowerfulCreatureDoes checks its three abilities: a draw as it enters with a creature with power 4 or greater,
// trample for your creatures, and a draw for each such creature that enters.
func TestGarruksUprisingDrawsAsItEntersAndAsAPowerfulCreatureDoes(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Garruk's Uprising", "Colossal Dreadmaw"}, with(append(forests(9), opponents("Hill Giant")...), "Grizzly Bears", "Colossal Dreadmaw")...))

	if got := mustCastAndCount(t, g); got != 2 { // the Dreadmaw and the drawn card
		t.Errorf("hand as it entered = %d cards, want 2", got)
	}
	if !mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordTrample) {
		t.Error("Grizzly Bears has no trample")
	}
	if mustPermanentNamed(t, g, 1, "Hill Giant").Keywords.Has(model.KeywordTrample) {
		t.Error("an opponent's Hill Giant has trample")
	}
	var dreadmaw model.ObjectID
	for _, id := range g.Hand(0) {
		if mustObject(t, g, id).Name == "Colossal Dreadmaw" {
			dreadmaw = id
		}
	}
	mustCastNamed(t, g, dreadmaw)
	if got := handSize(g); got != 2 {
		t.Errorf("hand after the Dreadmaw entered = %d cards, want 2", got)
	}
}

// mustCastNamed casts the card of player 0's hand and resolves it.
func mustCastNamed(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	if err := g.CastSpell(0, id, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", mustObject(t, g, id).Name, err)
	}
	mustResolveStack(t, g)
}

// TestGarruksUprisingDrawsNothingForAnOpponentsCreature checks "a creature you control with power 4 or greater enters".
func TestGarruksUprisingDrawsNothingForAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Colossal Dreadmaw", []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}, "Garruk's Uprising"))

	mustOpponentCastAndResolve(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
