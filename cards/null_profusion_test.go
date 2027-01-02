package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Its controller skips their draw step (614.1b, 500.11), and the other players don't.
func TestNullProfusionHasItsControllerSkipTheirDrawStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 0, Step: model.StepEnd,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Null Profusion"}},
	})

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got, want := len(g.Hand(1)), 1; got != want {
		t.Errorf("len(Hand(1)) in the opponent's main phase = %d, want %d", got, want)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	passRound(t, g)

	if got, want := g.Step(), model.StepPrecombatMain; got != want {
		t.Errorf("Step() after the upkeep of Null Profusion's controller = %v, want %v", got, want)
	}
	if got, want := len(g.Hand(0)), 0; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}
