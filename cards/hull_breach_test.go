package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHullBreachDestroysAnArtifactAnEnchantmentOrBoth checks "Choose one": the third mode destroys one of each.
func TestHullBreachDestroysAnArtifactAnEnchantmentOrBoth(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		mode    int
		targets []string
		left    []string
	}{
		{name: "an_artifact", mode: 0, targets: []string{"Sol Ring"}, left: []string{"Glorious Anthem"}},
		{name: "an_enchantment", mode: 1, targets: []string{"Glorious Anthem"}, left: []string{"Sol Ring"}},
		{name: "both", mode: 2, targets: []string{"Sol Ring", "Glorious Anthem"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Hull Breach"}, append(permanentsNamed("Mountain", "Forest"), opponents("Sol Ring", "Glorious Anthem")...)...))
			choices := engine.CastChoices{Modes: []int{tc.mode}}
			for _, name := range tc.targets {
				choices.Targets = append(choices.Targets, []model.Target{model.TargetObject(mustPermanentNamed(t, g, 1, name).ID)})
			}

			if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
				t.Fatalf("CastSpell(0, Hull Breach) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Permanents(1)); !slices.Equal(got, tc.left) {
				t.Errorf("player 1 controls %q, want %q", got, tc.left)
			}
		})
	}
}
