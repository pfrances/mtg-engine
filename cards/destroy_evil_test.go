package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDestroyEvilTargetsAToughCreatureOrAnEnchantment checks "Destroy target creature with toughness 4 or greater." and "Destroy target enchantment.":
// a 3/5 among them, and neither a smaller creature nor an artifact.
func TestDestroyEvilTargetsAToughCreatureOrAnEnchantment(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Destroy Evil"},
		with(theirs("Serra Angel", "Giant Spider", "Grizzly Bears", "Glorious Anthem", "Marble Diamond"), "Plains", "Plains")...))

	got := targetNames(g, mustInHand(t, g, "Destroy Evil"))

	slices.Sort(got)
	if want := []string{"Giant Spider", "Glorious Anthem", "Serra Angel"}; !slices.Equal(got, want) {
		t.Errorf("targets = %q, want %q", got, want)
	}
}

// TestDestroyEvilDestroysItsTarget checks that each mode destroys.
func TestDestroyEvilDestroysItsTarget(t *testing.T) {
	t.Parallel()

	for mode, name := range []string{"Serra Angel", "Glorious Anthem"} {
		g := mustGameAt(t, mainPhase([]string{"Destroy Evil"}, with(theirs("Serra Angel", "Glorious Anthem"), "Plains", "Plains")...))
		target := mustPermanentNamed(t, g, 1, name).ID

		choices := engine.CastChoices{Modes: []int{mode}, Targets: [][]model.Target{{model.TargetObject(target)}}}
		if err := g.CastSpell(0, mustInHand(t, g, "Destroy Evil"), choices); err != nil {
			t.Fatalf("CastSpell(mode %d) returned unexpected error: %v", mode, err)
		}
		mustResolveStack(t, g)

		if got := countNamed(g, 1, name); got != 0 {
			t.Errorf("%s survived mode %d", name, mode)
		}
	}
}
