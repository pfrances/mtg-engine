package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGainLandEntersTappedAndGainsOneLife checks "This land enters tapped." and "When this land enters, you gain 1 life." on each gain land.
func TestGainLandEntersTappedAndGainsOneLife(t *testing.T) {
	t.Parallel()

	for _, land := range []string{"Earth, Sector 001", "Risa", "Vulcan"} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Hand: []string{land}}, {Life: 20}}})

			id, err := g.PlayLand(0, g.Hand(0)[0])
			if err != nil {
				t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", land, err)
			}
			mustResolveStack(t, g)

			if o, _ := g.Object(id); !o.Tapped {
				t.Errorf("%s entered untapped", land)
			}
			if got := mustPlayer(t, g, 0).Life; got != 21 {
				t.Errorf("Player(0).Life = %d, want 21", got)
			}
		})
	}
}
