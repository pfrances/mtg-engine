package cards_test

import "testing"

// TestEtheriumSculptorMakesArtifactSpellsOfItsControllerCheaper checks "Artifact spells you cast cost {1} less to cast.".
func TestEtheriumSculptorMakesArtifactSpellsOfItsControllerCheaper(t *testing.T) {
	t.Parallel()

	assertArtifactSpellsCostOneLess(t, "Etherium Sculptor")
}
