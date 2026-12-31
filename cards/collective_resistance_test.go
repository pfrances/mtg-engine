package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCollectiveResistanceCostsAGreenMoreForEachModeBeyondTheFirst checks "Escalate {G}" (702.120a): {1}{G} for one mode, {1}{G}{G}{G} for the three.
func TestCollectiveResistanceCostsAGreenMoreForEachModeBeyondTheFirst(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Resistance", []string{"Forest", "Forest", "Forest", "Forest"},
		append(opponents("Sol Ring", "Glorious Anthem"), permanentsNamed("Hill Giant")...)...))
	ring, anthem := mustPermanentNamed(t, g, 1, "Sol Ring").ID, mustPermanentNamed(t, g, 1, "Glorious Anthem").ID
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID

	choices := engine.CastChoices{
		Modes:   []int{0, 1, 2},
		Targets: [][]model.Target{{model.TargetObject(ring)}, {model.TargetObject(anthem)}, {model.TargetObject(giant)}},
	}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Sol Ring", "Glorious Anthem"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if o := mustObject(t, g, giant); !o.Keywords.Has(model.KeywordHexproof) || !o.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Hill Giant keywords = %v, want hexproof and indestructible", o.Keywords)
	}
	if got := tappedPermanents(g); got != 4 {
		t.Errorf("tappedPermanents() = %d, want the 4 Forests of {1}{G}{G}{G}", got)
	}
}

// TestCollectiveResistanceWithOneModeCostsNoEscalate checks that the first mode is free of it (702.120a).
func TestCollectiveResistanceWithOneModeCostsNoEscalate(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Resistance", []string{"Forest", "Forest"}, opponents("Sol Ring")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Sol Ring").ID, 0)

	if got, want := names(g, g.Graveyard(1)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestCollectiveResistanceCannotBeCastWithTwoModesWithoutTheMana checks that escalate is part of the total cost (601.2f, 702.120a).
func TestCollectiveResistanceCannotBeCastWithTwoModesWithoutTheMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Resistance", []string{"Forest", "Forest"}, opponents("Sol Ring", "Glorious Anthem")...))

	choices := engine.CastChoices{
		Modes: []int{0, 1},
		Targets: [][]model.Target{
			{model.TargetObject(mustPermanentNamed(t, g, 1, "Sol Ring").ID)},
			{model.TargetObject(mustPermanentNamed(t, g, 1, "Glorious Anthem").ID)},
		},
	}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err == nil {
		t.Error("CastSpell() returned no error, want one: {1}{G}{G} with two Forests")
	}
}
