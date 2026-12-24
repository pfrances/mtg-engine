package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestValorousStanceGivesIndestructible checks "Target creature gains indestructible until end of turn.".
func TestValorousStanceGivesIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Valorous Stance", []string{"Plains", "Plains"}, opponents("Grizzly Bears")...))
	bears := g.Permanents(1)[0]

	mustCastAt(t, g, bears, 0)

	if o, _ := g.Object(bears); !o.Keywords.Has(model.KeywordIndestructible) {
		t.Error("Grizzly Bears has no indestructible")
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if o, _ := g.Object(bears); o.Keywords.Has(model.KeywordIndestructible) {
		t.Error("Grizzly Bears has indestructible the next turn")
	}
}

// TestValorousStanceDestroysACreatureWithToughnessFourOrGreater checks "Destroy target creature with toughness 4 or greater.".
func TestValorousStanceDestroysACreatureWithToughnessFourOrGreater(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Valorous Stance", []string{"Plains", "Plains"}, opponents("Hill Giant", "Giant Spider")...))
	spider := g.Permanents(1)[1]
	// The targets of the second mode, after those of the first, any creature.
	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Hill Giant", "Giant Spider", "Giant Spider"}; !slices.Equal(got, want) {
		t.Errorf("targets of Valorous Stance = %q, want %q", got, want)
	}

	mustCastAt(t, g, spider, 1)

	if got, want := names(g, g.Permanents(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}
