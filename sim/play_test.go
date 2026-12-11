package sim_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/sim"
)

// panickingChooser is a chooser that panics on the first choice it is asked for, as an engine that breaks while it plays.
type panickingChooser struct{}

func (panickingChooser) Choose(*engine.Game, engine.Choice) ([]int, bool) {
	panic("a chooser that breaks") //nolint:forbidigo // the panic of a broken engine is what the test plays
}

// TestPlayKeepsWhatWasCountedBeforeAPanic checks that a game that panics while it is played leaves in the stats what the agent did before (#248),
// which the daily simulation's fault of a panicked game reports: player 0, with nine Counterspells they can't cast, is asked at cleanup to discard down to seven (514.1),
// a choice of the game's chooser, which panics, after the agent has acted.
func TestPlayKeepsWhatWasCountedBeforeAPanic(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, owned(0, "Grizzly Bears")...)
	s.Players[0].Hand = times(9, "Counterspell")
	cfg := engine.Config{Format: engine.FormatNoCommander, Catalog: mustCatalog(t), Chooser: panickingChooser{}}
	g, err := engine.NewGameAt(cfg, s)
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	var stats sim.Stats
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Play(a game whose chooser panics) returned, want it to panic")
			}
		}()
		_ = sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: 5}, &stats)
	}()
	if stats.Acts == 0 {
		t.Errorf("after Play panicked on turn %d, stats = %+v, want the agent's acts before the panic kept", g.Turn(), stats)
	}
}

// TestPlayStopsAfterTheDefaultTurnWithNoTurnGiven checks that a game played with no turn to stop after (PlayOptions.StopAfter 0) is left as the turn after sim.DefaultStopAfter begins (#248):
// a game of two players with nothing but Islands, in libraries that last them past it, which no one can win before they run out (121.4), is played until then and no further.
func TestPlayStopsAfterTheDefaultTurnWithNoTurnGiven(t *testing.T) {
	t.Parallel()

	// The game checks what the simulated games do (simulationCheckEvery), as one with every check takes tens of seconds to play this long.
	cfg := engine.Config{
		Format: engine.FormatNoCommander, Catalog: mustCatalog(t),
		Checks: engine.Checks{Cards: true, RecomputeEvery: simulationCheckEvery, Report: testReport(t)},
	}
	islands := slices.Repeat([]string{"Island"}, sim.DefaultStopAfter)
	g, err := engine.NewGameAt(cfg, engine.Start{
		Turn: 1, Active: 0, Step: engine.StepUpkeep,
		Players: []engine.PlayerStart{{Life: 20, Library: islands}, {Life: 20, Library: islands}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	if err := sim.Play(g, sim.PlayOptions{Seed: 1}, nil); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	if got, want := g.Turn(), sim.DefaultStopAfter+1; got != want || alive(g) != 2 {
		t.Errorf("after Play(no turn given), turn %d with %d players in the game, want turn %d with both", got, alive(g), want)
	}
}
