package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPantherRobotCostsOneLessForEachArtifactYouControl checks "Affinity for artifacts": with two artifacts of yours it takes eight lands, and an opponent's
// artifacts don't count.
func TestPantherRobotCostsOneLessForEachArtifactYouControl(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		artifacts []engine.Permanent
		lands     int
		cast      bool
	}{
		"two of yours":                 {permanentsNamed("Hero's Blade", "Hero's Blade"), 8, true},
		"two of yours, one land short": {permanentsNamed("Hero's Blade", "Hero's Blade"), 7, false},
		"two of an opponent's":         {theirs("Hero's Blade", "Hero's Blade"), 8, false},
	} {
		g := mustGameAt(t, mainPhase([]string{"Panther Robot"}, append(c.artifacts, lands("Forest", c.lands)...)...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != c.cast {
			t.Errorf("%s: cast = %t (%v), want %t", name, got, err, c.cast)
		}
	}
}
