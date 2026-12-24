package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Every player skips their upkeep steps (614.1b, 500.11), so nothing triggers at the beginning of one (614.10).
func TestEonHubHasEveryPlayerSkipTheirUpkeepSteps(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepEnd,
		Players: []engine.PlayerStart{
			{Life: 20, Library: []string{"Island", "Island"}},
			{Life: 20, Library: []string{"Island", "Island"}},
		},
		Battlefield: []engine.Permanent{{Card: "Eon Hub"}, {Card: "Blood Tyrant"}},
	})

	for _, turn := range []int{4, 5} {
		passRound(g)

		if g.Turn() != turn || g.Step() != model.StepDraw {
			t.Fatalf("Turn(), Step() = %d, %v, want %d, %v", g.Turn(), g.Step(), turn, model.StepDraw)
		}
		mustPassTo(t, g, turn, model.StepEnd)
	}
	if got, want := g.Life(1), 20; got != want {
		t.Errorf("Life(1) after Blood Tyrant's controller skipped their upkeep = %d, want %d", got, want)
	}
}
