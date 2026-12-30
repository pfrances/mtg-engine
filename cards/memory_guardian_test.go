package cards_test

import "testing"

// TestMemoryGuardianHasAffinityForArtifacts checks "Affinity for artifacts": {4}{U}.
func TestMemoryGuardianHasAffinityForArtifacts(t *testing.T) {
	t.Parallel()

	assertAffinityForArtifacts(t, "Memory Guardian", 4, "Island")
}
