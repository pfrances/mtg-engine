package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const vision = "Vision, Synthezoid Avenger"

// TestVisionSeesSpellsCastOutOfTurn checks "Flying" and "Whenever a player casts a spell, if it isn't that player's turn, choose one — • Put a +1/+1 counter on
// Vision. • Vision phases out.".
func TestVisionSeesSpellsCastOutOfTurn(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Opt", []string{"Island"}, vision, "Island")
	s.Players[0].Hand = []string{"Opt"}
	g := mustGameAt(t, s)

	mustCastFromHandAndResolveOf(t, g, 1) // their own turn
	wantCounters(t, g, vision, 0)
	mustPass(t, g, 1)
	mustCastFromHandAndResolve(t, g) // yours, on their turn
	wantCounters(t, g, vision, 1)
	if !mustPermanentNamed(t, g, 0, vision).Keywords.Has(model.KeywordFlying) {
		t.Error("Vision doesn't fly")
	}
}

// TestVisionSeesAnOpponentsSpellOnYourTurnAndPhasesOut checks "a player" and the second mode.
func TestVisionSeesAnOpponentsSpellOnYourTurnAndPhasesOut(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Opt", []string{"Island"}, vision)
	s.Active = 0
	g := mustGameChoosingAt(t, choosingMode(1), s)
	mustPass(t, g, 0)

	mustCastFromHandAndResolveOf(t, g, 1)

	if got := countNamed(g, 0, vision); got != 0 {
		t.Errorf("Visions on the battlefield = %d, want 0: phased out", got)
	}
}

// mustCastFromHandAndResolveOf has the player cast the first card of their hand and everyone pass until the stack is empty.
func mustCastFromHandAndResolveOf(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	if err := g.CastSpell(p, g.Hand(p)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%d) returned unexpected error: %v", p, err)
	}
	mustResolveStack(t, g)
}
