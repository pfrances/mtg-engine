package cards_test

import (
	"testing"
)

// TestAcidicSlimeDestroysAnArtifactEnchantmentOrLand checks "When this creature enters, destroy target artifact, enchantment, or land.": not a creature, the controller's Forest
// being targeted when the opponent's permanent can't be.
func TestAcidicSlimeDestroysAnArtifactEnchantmentOrLand(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"Sol Ring", "Propaganda", "Island", "Hill Giant"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			board := with(opponents(target), "Forest", "Forest", "Forest", "Forest", "Forest")
			g := mustGameChoosingAt(t, targeting{target, "Forest"}, mainPhase([]string{"Acidic Slime"}, board...))

			mustCastFromHandAndResolve(t, g)

			if got := countNamed(g, 1, target); (got == 1) != (target == "Hill Giant") {
				t.Errorf("the opponent has %d %s", got, target)
			}
		})
	}
}
