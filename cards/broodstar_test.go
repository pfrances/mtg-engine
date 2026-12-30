package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestBroodstarHasAffinityForArtifacts checks "Affinity for artifacts": {8}{U}{U}.
func TestBroodstarHasAffinityForArtifacts(t *testing.T) {
	t.Parallel()

	assertAffinityForArtifacts(t, "Broodstar", 8, "Island", "Island")
}

// TestBroodstarIsAsBigAsTheArtifactsOfItsController checks "Broodstar's power and toughness are each equal to the number of artifacts you control.".
func TestBroodstarIsAsBigAsTheArtifactsOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Broodstar", "Sol Ring", "Sol Ring", "Forest"), engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1})...))

	if got := powerToughness(t, g, "Broodstar"); got != [2]int{2, 2} {
		t.Errorf("Broodstar is %v, want [2 2]", got)
	}
}
