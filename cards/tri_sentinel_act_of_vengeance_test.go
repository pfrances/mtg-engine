package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const triSentinel = "Tri-Sentinel, Act of Vengeance"

// TestTriSentinelDamagesACreatureOfEachOpponent checks "Flying, menace, trample" and "When Tri-Sentinel enters, for each opponent, Tri-Sentinel deals 3 damage to up
// to one target creature that player controls.".
func TestTriSentinelDamagesACreatureOfEachOpponent(t *testing.T) {
	t.Parallel()

	perms := append(lands("Island", 7), permanentsNamed("Grizzly Bears", "Hill Giant", "Llanowar Elves")...)
	perms[8].Owner, perms[8].EnteredUnder = 1, 1
	perms[9].Owner, perms[9].EnteredUnder = 2, 2
	s := threePlayers(perms...)
	s.Players[0].Hand = []string{triSentinel}
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears", "Hill Giant", "Llanowar Elves"}, s)

	mustCastFromHandAndResolve(t, g)

	if countNamed(g, 1, "Hill Giant") != 0 || countNamed(g, 2, "Llanowar Elves") != 0 || countNamed(g, 0, "Grizzly Bears") != 1 {
		t.Errorf("Permanents = %q, %q and %q, want a creature of each opponent destroyed",
			names(g, g.Permanents(0)), names(g, g.Permanents(1)), names(g, g.Permanents(2)))
	}
	got := mustPermanentNamed(t, g, 0, triSentinel)
	for _, keyword := range []model.Keyword{model.KeywordFlying, model.KeywordMenace, model.KeywordTrample} {
		if !got.Keywords.Has(keyword) {
			t.Errorf("keywords = %v, want flying, menace and trample", got.Keywords)
		}
	}
}

// TestTriSentinelIsUnearthed checks "Unearth {7}".
func TestTriSentinelIsUnearthed(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, lands("Island", 7)...)
	s.Players[0].Graveyard = []string{triSentinel}
	g := mustGameAt(t, s)

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Tri-Sentinel) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if !mustPermanentNamed(t, g, 0, triSentinel).Keywords.Has(model.KeywordHaste) {
		t.Error("the unearthed Tri-Sentinel has no haste")
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{triSentinel}) {
		t.Errorf("Exile() = %q, want Tri-Sentinel", got)
	}
}
