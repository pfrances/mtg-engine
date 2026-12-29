package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestExorciseTargetsAnArtifactAnEnchantmentOrAPowerfulCreature checks "Exile target artifact, enchantment, or creature with power 4 or greater.":
// not a creature with power 3, nor a land.
func TestExorciseTargetsAnArtifactAnEnchantmentOrAPowerfulCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Exorcise"},
		with(theirs("Serra Angel", "Grizzly Bears", "Glorious Anthem", "Marble Diamond", "Forest"), "Plains", "Plains")...))

	got := targetNames(g, mustInHand(t, g, "Exorcise"))

	slices.Sort(got)
	if want := []string{"Glorious Anthem", "Marble Diamond", "Serra Angel"}; !slices.Equal(got, want) {
		t.Errorf("targets = %q, want %q", got, want)
	}
}

// TestExorciseExilesItsTarget checks "Exile".
func TestExorciseExilesItsTarget(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Exorcise"}, with(theirs("Serra Angel"), "Plains", "Plains")...))

	mustCast(t, g, "Exorcise", model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID))
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Serra Angel"}) {
		t.Errorf("Exile() = %q, want Serra Angel", got)
	}
}
