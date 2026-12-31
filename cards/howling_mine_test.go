package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHowlingMineHasEachPlayerDrawAnAdditionalCard checks "At the beginning of each player's draw step, if this artifact is untapped, that player draws an additional card.".
func TestHowlingMineHasEachPlayerDrawAnAdditionalCard(t *testing.T) {
	t.Parallel()

	for tapped, want := range map[bool]int{false: 2, true: 1} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{
				{Life: 20},
				{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			},
			Battlefield: []engine.Permanent{{Card: "Howling Mine", Tapped: tapped}},
		})

		mustPassTo(t, g, 4, model.StepPrecombatMain)

		if got := len(g.Hand(1)); got != want {
			t.Errorf("with Howling Mine tapped %t, len(Hand(1)) = %d, want %d", tapped, got, want)
		}
	}
}
