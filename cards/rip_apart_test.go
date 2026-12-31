package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRipApartDamagesACreatureOrDestroysAnArtifactOrEnchantment checks both modes.
func TestRipApartDamagesACreatureOrDestroysAnArtifactOrEnchantment(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		mode   int
		target string
	}{
		{mode: 0, target: "Hill Giant"},
		{mode: 1, target: "Glorious Anthem"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Rip Apart"}, append(permanentsNamed("Mountain", "Plains"), opponents(tc.target)...)...))
			target := mustPermanentNamed(t, g, 1, tc.target).ID

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{tc.mode}, Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
				t.Fatalf("CastSpell(0, Rip Apart) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := countNamed(g, 1, tc.target); got != 0 {
				t.Errorf("player 1 still controls %s", tc.target)
			}
		})
	}
}
