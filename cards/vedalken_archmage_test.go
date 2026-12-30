package cards_test

import "testing"

// TestVedalkenArchmageDrawsAsItsControllerCastsAnArtifactSpell checks "Whenever you cast an artifact spell, draw a card.".
func TestVedalkenArchmageDrawsAsItsControllerCastsAnArtifactSpell(t *testing.T) {
	t.Parallel()

	artifactSpell, other, opponents := mustCastAnArtifactASpellAndAnOpponents(t, "Vedalken Archmage", handSize)

	if artifactSpell != 1 || other != 0 || opponents != 0 {
		t.Errorf("cards drawn for an artifact spell, another and an opponent's = %d, %d, %d, want 1, 0, 0", artifactSpell, other, opponents)
	}
}
