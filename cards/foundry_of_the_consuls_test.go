package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestFoundryOfTheConsulsCreatesTwoThopters checks "{5}, {T}, Sacrifice this land: Create two 1/1 colorless Thopter artifact creature tokens with flying.".
func TestFoundryOfTheConsulsCreatesTwoThopters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(lands("Forest", 5), permanentsNamed("Foundry of the Consuls")...)...))

	mustActivateAndResolve(t, g, "Foundry of the Consuls", 1)

	if got := countNamed(g, 0, "Thopter Token"); got != 2 {
		t.Errorf("player 0 controls %d Thopters, want 2", got)
	}
	if got := countNamed(g, 0, "Foundry of the Consuls"); got != 0 {
		t.Error("Foundry of the Consuls is still there, want it sacrificed")
	}
}

// TestFoundryOfTheConsulsCreatesNothingWithFourMana checks "{5}".
func TestFoundryOfTheConsulsCreatesNothingWithFourMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(lands("Forest", 4), permanentsNamed("Foundry of the Consuls")...)...))

	assertCantActivate(t, g, "Foundry of the Consuls", 1, engine.CastChoices{})
}
