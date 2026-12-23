package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAzusaLetsYouPlayTwoAdditionalLands checks "You may play two additional lands on each of your turns": three of the four lands in hand are played.
func TestAzusaLetsYouPlayTwoAdditionalLands(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest", "Forest", "Forest", "Forest"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Azusa, Lost but Seeking"}},
	})

	if got := landsPlayedThisTurn(g); got != 3 {
		t.Errorf("lands played this turn = %d, want 3", got)
	}
}
