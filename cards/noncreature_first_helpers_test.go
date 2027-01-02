package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustPassToCombatAfterOpt is a game in which player 0, with the permanents and an Island, has cast Opt if they are to, then passed to their beginning of combat,
// everything it triggered resolved.
func mustPassToCombatAfterOpt(t *testing.T, chooser engine.Chooser, opt bool, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	g := mustGameChoosingAt(t, chooser, mainPhase([]string{"Opt"}, with(permanents, "Island")...))
	if opt {
		mustCastFromHandAndResolve(t, g)
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	return g
}

// mustPassToOpponentsCombatAfterOpt is a game in player 1's turn in which player 0, with the permanents and an Island, has cast Opt, then passed to the
// beginning of combat, everything it triggered resolved.
func mustPassToOpponentsCombatAfterOpt(t *testing.T, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Opt"}, with(permanents, "Island")...)
	s.Active = 1
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Island") // Opt draws the Island; a discover would find the Giant
	g := mustGameAt(t, s)
	mustPass(t, g, 1)
	mustCast(t, g, "Opt")
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	return g
}
