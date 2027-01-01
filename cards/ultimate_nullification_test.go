package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUltimateNullificationExilesCreaturesAndGraveyards checks "As an additional cost to cast this spell, sacrifice a legendary creature." and "Exile all
// creatures and graveyards. Put Ultimate Nullification on the bottom of its owner's library.".
func TestUltimateNullificationExilesCreaturesAndGraveyards(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Ultimate Nullification"}, with(theirs("Hill Giant"), "Tobias Andrion", "Sol Ring", "Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Graveyard = []string{"Opt"}
	s.Players[1].Graveyard = []string{"Forest"}
	g := mustGameAt(t, s)

	choices := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Tobias Andrion").ID}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Ultimate Nullification) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	got := names(g, g.Exile())
	slices.Sort(got)
	if want := []string{"Forest", "Hill Giant", "Opt", "Tobias Andrion"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if len(g.Graveyard(0))+len(g.Graveyard(1)) != 0 {
		t.Errorf("graveyards = %q and %q, want empty", names(g, g.Graveyard(0)), names(g, g.Graveyard(1)))
	}
	if got := names(g, g.Library(0))[0]; got != "Ultimate Nullification" {
		t.Errorf("bottom of the library = %s, want Ultimate Nullification", got)
	}
	mustPermanentNamed(t, g, 0, "Sol Ring")
}

// TestUltimateNullificationNeedsALegendaryCreatureToSacrifice checks "sacrifice a legendary creature": another creature won't do.
func TestUltimateNullificationNeedsALegendaryCreatureToSacrifice(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Ultimate Nullification"}, with(nil, "Hill Giant", "Plains", "Plains", "Plains", "Plains", "Plains")...))

	choices := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err == nil {
		t.Error("CastSpell(0, Ultimate Nullification) sacrificing Hill Giant returned no error, want it refused")
	}
}
