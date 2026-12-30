package cards_test

import "testing"

// TestThoughtMonitorHasAffinityForArtifacts checks "Affinity for artifacts": {6}{U}.
func TestThoughtMonitorHasAffinityForArtifacts(t *testing.T) {
	t.Parallel()

	assertAffinityForArtifacts(t, "Thought Monitor", 6, "Island")
}

// TestThoughtMonitorDrawsTwoCardsAsItEnters checks "When this creature enters, draw two cards.".
func TestThoughtMonitorDrawsTwoCardsAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Thought Monitor"}, append(plates(6), permanentsNamed("Island")...)...))

	if got := mustCastAndCount(t, g); got != 2 {
		t.Errorf("hand = %d cards, want 2", got)
	}
}
