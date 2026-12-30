package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// mustCastAnArtifactASpellAndAnOpponents casts, each in a game of its own with the card on the battlefield, an artifact spell of its controller, a spell of theirs that
// is none and an opponent's artifact spell, and has count say what the card did in each.
func mustCastAnArtifactASpellAndAnOpponents(t *testing.T, card string, count func(*engine.Game) int) (artifactSpell, other, opponents int) {
	t.Helper()

	for _, cast := range []struct {
		spell string
		did   *int
	}{{"Sol Ring", &artifactSpell}, {"Grizzly Bears", &other}} {
		g := mustGameAt(t, mainPhase([]string{cast.spell}, with(forests(2), card)...))
		mustCastFromHandAndResolve(t, g)
		*cast.did = count(g)
	}

	g := mustGameAt(t, opponentsTurn("Sol Ring", []string{"Mountain"}, card))
	mustOpponentCastAndResolve(t, g)
	return artifactSpell, other, count(g)
}
