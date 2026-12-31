package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCountOnLuckLetsYouPlayTheTopCardThisTurn checks "At the beginning of your upkeep, exile the top card of your library. You may play that card this turn.".
func TestCountOnLuckLetsYouPlayTheTopCardThisTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Count on Luck", "Forest", "Forest")...)
	s.Step = model.StepUpkeep
	s.Players[0].Library = engine.NewLibrary("Island", "Grizzly Bears")
	g := mustGameAt(t, s)
	mustResolveStack(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPrecombatMain)

	if err := g.CastSpell(0, g.Exile()[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Grizzly Bears) this turn returned unexpected error: %v", err)
	}
}

// TestCountOnLuckExilesNothingAtAnOpponentsUpkeep checks "your upkeep".
func TestCountOnLuckExilesNothingAtAnOpponentsUpkeep(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Count on Luck")...)
	s.Step, s.Active = model.StepUpkeep, 1
	g := mustGameAt(t, s)

	mustResolveStack(t, g)

	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want nothing", got)
	}
}

// TestCountOnLucksCardCantBePlayedOnALaterTurn checks "this turn".
func TestCountOnLucksCardCantBePlayedOnALaterTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Count on Luck", "Forest", "Forest")...)
	s.Step = model.StepUpkeep
	s.Players[0].Library = engine.NewLibrary("Island", "Island", "Island", "Island", "Grizzly Bears")
	s.Players[1].Library = engine.NewLibrary("Island", "Island")
	g := mustGameAt(t, s)
	mustResolveStack(t, g)
	bears := g.Exile()[0]

	mustPassTo(t, g, g.Turn()+2, model.StepPrecombatMain)

	if err := g.CastSpell(0, bears, engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, Grizzly Bears) on a later turn returned no error")
	}
}
