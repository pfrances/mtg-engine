package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExplorationLetsYouPlayAnAdditionalLand checks "You may play an additional land on each of your turns": two of the three lands in hand are played.
func TestExplorationLetsYouPlayAnAdditionalLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest", "Forest", "Forest"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Exploration"}},
	})

	if got := landsPlayedThisTurn(g); got != 2 {
		t.Errorf("lands played this turn = %d, want 2", got)
	}
}
