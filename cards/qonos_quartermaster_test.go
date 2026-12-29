package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestQonosQuartermasterKeepsItsManaUntilEndOfTurn checks "Whenever this creature attacks, add one mana of any color. Until end of turn, you don't lose this mana as steps and phases end.": the {R} is still there in the postcombat main phase, and gone on the next turn (500.5, 514.2).
func TestQonosQuartermasterKeepsItsManaUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, colorPicker{color: model.ColorRed}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Qo'noS Quartermaster"}},
	})
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 1 {
		t.Errorf("Player(0).ManaPool[Red] in the postcombat main phase = %d, want 1", got)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 0 {
		t.Errorf("Player(0).ManaPool[Red] on the next turn = %d, want 0", got)
	}
}
