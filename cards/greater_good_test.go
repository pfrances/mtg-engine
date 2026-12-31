package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGreaterGoodDrawsThePowerOfTheSacrificedCreatureThenDiscardsThree checks "Sacrifice a creature: Draw cards equal to the sacrificed creature's power, then
// discard three cards.".
func TestGreaterGoodDrawsThePowerOfTheSacrificedCreatureThenDiscardsThree(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Greater Good", "Steel Hellkite", "Mind Stone")...)
	s.Players[0].Library = engine.NewLibrary(slices.Repeat([]string{"Forest"}, 7)...)
	g := mustGameAt(t, s)
	good := mustPermanentNamed(t, g, 0, "Greater Good").ID

	if err := g.ActivateAbility(0, good, 0, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Mind Stone").ID}}); err == nil {
		t.Fatal("activating by sacrificing a noncreature returned no error")
	}
	mustActivate(t, g, "Greater Good", 0, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Steel Hellkite").ID}})
	mustResolveStack(t, g)

	if got := [3]int{handSize(g), len(g.Library(0)), len(g.Graveyard(0))}; got != [3]int{2, 2, 4} {
		t.Errorf("cards in hand, library and graveyard = %v, want [2 2 4]", got)
	}
}
