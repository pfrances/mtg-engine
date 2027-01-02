package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const marVell = "Captain Mar-Vell, Space-Born"

// TestCaptainMarVellGivesFlashOnlyOnceAnOpponentHasCastASpell checks "As long as an opponent has cast a spell this turn, you may cast spells as though they
// had flash.", with a spell of its own controller that doesn't count, and "Flying, vigilance".
func TestCaptainMarVellGivesFlashOnlyOnceAnOpponentHasCastASpell(t *testing.T) {
	t.Parallel()

	// mustAfterOpt is a game in player 1's turn where player 0 has priority again after the named player's Opt has resolved.
	mustAfterOpt := func(t *testing.T, caster model.PlayerID) *engine.Game {
		t.Helper()

		s := opponentsTurn("Opt", []string{"Island"}, marVell, "Island", "Forest", "Forest")
		s.Players[0].Hand = []string{"Grizzly Bears", "Opt"}
		g := mustGameAt(t, s)
		if caster == 1 {
			mustOpponentCastAndResolve(t, g)
			mustPass(t, g, 1)
			return g
		}
		mustPass(t, g, 1)
		mustCast(t, g, "Opt")
		mustResolveStack(t, g)
		mustPass(t, g, 1)
		return g
	}

	own := mustAfterOpt(t, 0)
	keywords := mustPermanentNamed(t, own, 0, marVell).Keywords
	if !keywords.Has(model.KeywordFlying) || !keywords.Has(model.KeywordVigilance) {
		t.Errorf("Keywords = %v, want flying and vigilance", keywords)
	}
	if err := own.CastSpell(0, mustInHand(t, own, "Grizzly Bears"), engine.CastChoices{}); err == nil {
		t.Errorf("CastSpell(Grizzly Bears) after only its caster's spell returned no error, want it refused")
	}
	mustCast(t, mustAfterOpt(t, 1), "Grizzly Bears")
}
