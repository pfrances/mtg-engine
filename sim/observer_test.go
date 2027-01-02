package sim_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// tellings is an observer that keeps what it is told, one telling after the other.
type tellings struct {
	told [][]engine.Observed
}

func (o *tellings) Observe(_ *engine.Game, happened []engine.Observed) {
	o.told = append(o.told, slices.Clone(happened))
}

// TestObserverIsToldTheSameOfAGameHoweverItIsPlayed plays the regression game (see TestSimulatedGameComesToItsEnd) in the four ways a game is played:
// each choice made at once, each waited for, waited for with clones played ahead, and in a game that can't be replayed (docs/adr/0003-events-told-per-act.md).
func TestObserverIsToldTheSameOfAGameHoweverItIsPlayed(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("plays whole games, which takes seconds")
	}

	const seed = 1
	play := func(cfg engine.Config, rolloutEvery int) [][]engine.Observed {
		t.Helper()

		var observer tellings
		cfg.Format, cfg.Seed, cfg.Catalog, cfg.Observer = model.FormatCommander, seed, mustCatalog(t), &observer
		g, err := engine.NewGame(cfg, regressionDecks[:])
		if err != nil {
			t.Fatalf("NewGame() returned unexpected error: %v", err)
		}
		if err := sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: simulationTurnLimit, RolloutEvery: rolloutEvery}, nil); err != nil {
			t.Fatalf("Play() returned unexpected error: %v", err)
		}
		return observer.told
	}

	want := play(engine.Config{}, 0)
	if len(want) == 0 {
		t.Fatal("the observer was told nothing of the game")
	}
	tests := []struct {
		name         string
		cfg          engine.Config
		rolloutEvery int
	}{
		{name: "each choice waited for", cfg: engine.Config{Chooser: engine.Declining{}}},
		{name: "waited for with clones played ahead", cfg: engine.Config{Chooser: engine.Declining{}}, rolloutEvery: simulationRolloutEvery},
		{name: "unreplayable", cfg: engine.Config{Unreplayable: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := play(tc.cfg, tc.rolloutEvery)
			for i := range min(len(got), len(want)) {
				if g, w := fmt.Sprintf("%+v", got[i]), fmt.Sprintf("%+v", want[i]); g != w {
					t.Fatalf("telling %d = %s, want %s", i, g, w)
				}
			}
			if len(got) != len(want) {
				t.Errorf("told %d times, want %d", len(got), len(want))
			}
		})
	}
}
