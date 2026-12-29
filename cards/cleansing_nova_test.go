package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// cleansingNovaGame casts Cleansing Nova with the mode, over a creature, an artifact and an enchantment.
func cleansingNovaGame(t *testing.T, mode int) *engine.Game {
	t.Helper()

	g := mustGameAt(t, mainPhase([]string{"Cleansing Nova"},
		with(theirs("Hill Giant", "Glorious Anthem"), "Plains", "Plains", "Plains", "Plains", "Plains", "Marble Diamond")...))
	if err := g.CastSpell(0, mustInHand(t, g, "Cleansing Nova"), engine.CastChoices{Modes: []int{mode}}); err != nil {
		t.Fatalf("CastSpell(mode %d) returned unexpected error: %v", mode, err)
	}
	mustResolveStack(t, g)
	return g
}

// TestCleansingNovaDestroysAllCreatures checks "Destroy all creatures.".
func TestCleansingNovaDestroysAllCreatures(t *testing.T) {
	t.Parallel()

	g := cleansingNovaGame(t, 0)

	if got := permanentsCount(g, "Hill Giant"); got != 0 {
		t.Errorf("Hill Giant survived, want it destroyed")
	}
	if got := permanentsCount(g, "Marble Diamond") + permanentsCount(g, "Glorious Anthem"); got != 2 {
		t.Errorf("%d of the artifact and the enchantment survived, want both", got)
	}
}

// TestCleansingNovaDestroysAllArtifactsAndEnchantments checks "Destroy all artifacts and enchantments.".
func TestCleansingNovaDestroysAllArtifactsAndEnchantments(t *testing.T) {
	t.Parallel()

	g := cleansingNovaGame(t, 1)

	if got := permanentsCount(g, "Marble Diamond") + permanentsCount(g, "Glorious Anthem"); got != 0 {
		t.Errorf("%d of the artifact and the enchantment survived, want none", got)
	}
	if got := permanentsCount(g, "Hill Giant"); got != 1 {
		t.Errorf("Hill Giant was destroyed, want it kept")
	}
}
