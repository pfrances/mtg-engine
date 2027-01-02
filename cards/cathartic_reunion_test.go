package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCatharticReunionDiscardsTwoToDrawThree checks "As an additional cost to cast this spell, discard two cards. Draw three cards.".
func TestCatharticReunionDiscardsTwoToDrawThree(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Cathartic Reunion", "Sol Ring", "Hill Giant"}, permanentsNamed("Mountain", "Mountain")...))

	discarded := []model.ObjectID{g.Hand(0)[1], g.Hand(0)[2]}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: discarded}); err != nil {
		t.Fatalf("CastSpell(0, Cathartic Reunion) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("len(Hand(0)) = %d, want 3", got)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Sol Ring", "Hill Giant", "Cathartic Reunion"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

func TestCatharticReunionCantBeCastWithOneOtherCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Cathartic Reunion", "Sol Ring"}, permanentsNamed("Mountain", "Mountain")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err == nil {
		t.Errorf("CastSpell(0, Cathartic Reunion) returned no error, want one: one card can't pay for discarding two")
	}
}
