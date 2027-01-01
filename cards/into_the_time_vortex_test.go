package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIntoTheTimeVortexCascadesAndRebounds checks "Cascade" and "Rebound".
func TestIntoTheTimeVortexCascadesAndRebounds(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Into the Time Vortex"}, lands("Mountain", 5)...)
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Forest", "Forest", "Grizzly Bears")
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Into the Time Vortex")

	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("Grizzly Bears permanents = %d, want 1", got)
	}
	if got := names(g, g.Exile()); len(got) != 1 || got[0] != "Into the Time Vortex" {
		t.Errorf("Exile() = %q, want only Into the Time Vortex", got)
	}

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Hill Giant"); got != 1 {
		t.Errorf("Hill Giant permanents = %d, want 1: it was cast again from exile", got)
	}
}
