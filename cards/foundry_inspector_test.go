package cards_test

import "testing"

// TestFoundryInspectorMakesArtifactSpellsOfItsControllerCheaper checks "Artifact spells you cast cost {1} less to cast.".
func TestFoundryInspectorMakesArtifactSpellsOfItsControllerCheaper(t *testing.T) {
	t.Parallel()

	assertArtifactSpellsCostOneLess(t, "Foundry Inspector")
}
