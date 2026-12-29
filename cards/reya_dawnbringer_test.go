package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// reyaStart is a start of player 0's main phase with Reya on the battlefield and a creature card in each graveyard, an artifact card before yours.
func reyaStart() engine.Start {
	s := mainPhase(nil, permanentsNamed("Reya Dawnbringer")...)
	s.Players[0].Graveyard = []string{"Sol Ring", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Hill Giant"}
	return s
}

// TestReyaDawnbringerReturnsACreatureCardAtYourUpkeep checks "At the beginning of your upkeep, you may return target creature card from your graveyard to
// the battlefield.": not at an opponent's upkeep, nor a card of theirs.
func TestReyaDawnbringerReturnsACreatureCardAtYourUpkeep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, reyaStart())

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
		t.Fatalf("%d Grizzly Bears returned at the opponent's upkeep, want none", got)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("player 0 controls %d Grizzly Bears, want 1", got)
	}
	if got := permanentsCount(g, "Hill Giant"); got != 0 {
		t.Errorf("Hill Giant returned, want it kept in the opponent's graveyard")
	}
}

// TestReyaDawnbringerMayReturnNothing checks "you may".
func TestReyaDawnbringerMayReturnNothing(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, reyaStart())

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears returned, want it left as declined")
	}
}
