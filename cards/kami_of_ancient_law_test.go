package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestKamiOfAncientLawIsSacrificedToDestroyAnEnchantment checks "Sacrifice this creature: Destroy target enchantment.".
func TestKamiOfAncientLawIsSacrificedToDestroyAnEnchantment(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Kami of Ancient Law"), opponents("Bad Moon")...)...))

	mustActivateAndResolve(t, g, "Kami of Ancient Law", 0, model.TargetObject(g.Permanents(1)[0]))

	if got := len(g.Permanents(0)) + len(g.Permanents(1)); got != 0 {
		t.Errorf("%d permanents are left, want none", got)
	}
}
