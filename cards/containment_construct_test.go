package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// discardingTwo is a game where player 0 casts Careful Study and discards the Hill Giant and the Grizzly Bears it draws, the chooser making their choices.
func discardingTwo(t *testing.T, chooser engine.Chooser, card string) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Careful Study"}, with(lands("Island", 1), card, "Mountain", "Mountain", "Forest", "Forest")...)
	s.Players[0].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Grizzly Bears", "Hill Giant")
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest")
	g := mustGameChoosingAt(t, chooser, s)
	mustCastAndResolve(t, g, "Careful Study")
	return g
}

// castableFromExile reports whether player 0 can cast the exiled card of that name now.
func castableFromExile(t *testing.T, g *engine.Game, name string) bool {
	t.Helper()

	for _, id := range g.Exile() {
		if mustObject(t, g, id).Name == name {
			return g.CastSpell(0, id, engine.CastChoices{}) == nil
		}
	}
	t.Fatalf("Exile() = %q, want %s", names(g, g.Exile()), name)
	return false
}

// TestContainmentConstructLetsItsControllerPlayADiscardedCardThisTurnOnly checks "Whenever you discard a card, you may exile that card from your graveyard. If
// you do, you may play that card this turn.".
func TestContainmentConstructLetsItsControllerPlayADiscardedCardThisTurnOnly(t *testing.T) {
	t.Parallel()

	g := discardingTwo(t, engine.DefaultChooser{}, "Containment Construct")
	if !castableFromExile(t, g, "Grizzly Bears") {
		t.Errorf("Grizzly Bears isn't castable from exile this turn")
	}

	later := discardingTwo(t, engine.DefaultChooser{}, "Containment Construct")
	mustPassTo(t, later, 5, model.StepPrecombatMain)
	if castableFromExile(t, later, "Grizzly Bears") {
		t.Errorf("Grizzly Bears is castable from exile on a later turn")
	}
}

// TestContainmentConstructLeavesADeclinedCardInTheGraveyard checks the "may" of "you may exile that card".
func TestContainmentConstructLeavesADeclinedCardInTheGraveyard(t *testing.T) {
	t.Parallel()

	g := discardingTwo(t, decliner{declined: []model.Action{model.ActionExile}}, "Containment Construct")

	if got := len(g.Exile()); got != 0 {
		t.Errorf("Exile() = %q, want none", names(g, g.Exile()))
	}
}

// TestContainmentConstructIgnoresAnOpponentsDiscard checks "Whenever you discard".
func TestContainmentConstructIgnoresAnOpponentsDiscard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Careful Study", []string{"Island"}, "Containment Construct"))

	mustOpponentCastAndResolve(t, g)

	if got := len(g.Exile()); got != 0 {
		t.Errorf("Exile() = %q, want none", names(g, g.Exile()))
	}
}
