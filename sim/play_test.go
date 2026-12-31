package sim_test

import (
	"errors"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// panickingChooser is a chooser that panics on the first choice it is asked for, as an engine that breaks while it plays.
type panickingChooser struct{}

func (panickingChooser) Choose(engine.PlayerView, choices.Choice) ([]int, bool) {
	panic("a chooser that breaks") //nolint:forbidigo // the panic of a broken engine is what the test plays
}

// TestPlayKeepsWhatWasCountedBeforeAPanic checks that a game that panics while it is played leaves in the stats what the agent did before (#248),
// which the daily simulation's fault of a panicked game reports: player 0, with nine Counterspells they can't cast, is asked at cleanup to discard down to seven (514.1),
// a choice of the game's chooser, which panics, after the agent has acted.
func TestPlayKeepsWhatWasCountedBeforeAPanic(t *testing.T) {
	t.Parallel()

	s := agentStart(model.StepPrecombatMain, owned(0, "Grizzly Bears")...)
	s.Players[0].Hand = times(9, "Counterspell")
	cfg := engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Chooser: panickingChooser{}}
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

// islandsGame starts a game of two players on the turn, with nothing but the Islands of their library to play, so that no one wins before one runs out of them (704.5b).
// It checks what the simulated games do (simulationCheckEvery).
func islandsGame(t *testing.T, turn, library int) *engine.Game {
	t.Helper()

	cfg := engine.Config{
		Format: model.FormatNoCommander, Catalog: mustCatalog(t),
		Checks: engine.Checks{Cards: true, Choices: true, RecomputeEvery: simulationCheckEvery, Report: testReport(t)},
	}
	g, err := engine.NewGameAt(cfg, engine.Start{
		Turn: turn, Active: 0, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(times(library, "Island")...)}, {Life: 20, Library: engine.NewLibrary(times(library, "Island")...)}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	return g
}

// TestPlayStopsAfterTheTurnGiven checks that a game is left as the turn after the one given (PlayOptions.StopAfter) begins, and no sooner or later (#248).
func TestPlayStopsAfterTheTurnGiven(t *testing.T) {
	t.Parallel()

	const stopAfter = 9
	g := islandsGame(t, 5, 10)
	if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: stopAfter}, nil); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	if got, want := g.Turn(), stopAfter+1; got != want || alive(g) != 2 {
		t.Errorf("after Play(StopAfter %d), turn %d with %d players in the game, want turn %d with both", stopAfter, got, alive(g), want)
	}
}

// TestPlayStopsWithMorePermanentsThanGiven checks that a game whose board grows without end, as Scute Swarms copy themselves on each land drop, is left as it is once more permanents
// than PlayOptions.MostPermanents are on the battlefield, long before its turn to stop after (#533).
func TestPlayStopsWithMorePermanentsThanGiven(t *testing.T) {
	t.Parallel()

	const stopAfter, most = 80, 40
	forests := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, engine.Start{
		Turn: 13, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(times(60, "Forest")...)}, {Life: 20, Library: engine.NewLibrary(times(60, "Forest")...)}},
		Battlefield: append(owned(0, forests...), owned(0, "Scute Swarm")...),
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}

	if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: stopAfter, MostPermanents: most}, nil); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	// Each act adds one permanent at most here, a land or a token, so the game is left as soon as it has one too many.
	if got := len(g.Permanents(0)) + len(g.Permanents(1)); got != most+1 || g.Turn() > stopAfter || g.IsOver() {
		t.Errorf("after Play(MostPermanents %d), %d permanents on turn %d, over: %t, want %d permanents in a game still going by turn %d", most, got, g.Turn(), g.IsOver(), most+1, stopAfter)
	}
}

// TestPlayLeavesAClonePlayedAheadWithMorePermanentsThanGiven checks that a clone played ahead (PlayOptions.RolloutEvery) is left at MostPermanents as the game is (#533):
// the game is left during the second turn, as its second Island is played, so a clone played ahead of each turn acts as often as the game, not on to the end of that turn.
func TestPlayLeavesAClonePlayedAheadWithMorePermanentsThanGiven(t *testing.T) {
	t.Parallel()

	g := islandsGame(t, 5, 10)
	var stats sim.Stats
	if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: 9, RolloutEvery: 1, MostPermanents: 1}, &stats); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	if g.Turn() != 6 || stats.Clones != 2 || stats.CloneActs != stats.Acts {
		t.Errorf("after Play(MostPermanents 1) on turn %d, stats = %+v, want turn 6, 2 clones and as many acts by them as by the game", g.Turn(), stats)
	}
}

// TestPlayEndsAsAnEffectEndsTheGame checks that Play ends once an effect has a player win, with every player still in the game (104.2b).
func TestPlayEndsAsAnEffectEndsTheGame(t *testing.T) {
	t.Parallel()

	g, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 25}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}

	if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: 5}, nil); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	if winner, won := g.Winner(); !won || winner != 0 {
		t.Errorf("Winner() after Play = %d, %t, want 0, true", winner, won)
	}
}

// TestPlayRefusesAGameWithoutATurnToStopAfter checks that a game isn't played at all without a turn to stop after (PlayOptions.StopAfter), as it might never end (104.4b) (#233).
func TestPlayRefusesAGameWithoutATurnToStopAfter(t *testing.T) {
	t.Parallel()

	for _, stopAfter := range []int{0, -1} {
		g := islandsGame(t, 5, 10)
		before := g.Fingerprint()
		var stats sim.Stats
		if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: stopAfter}, &stats); err == nil {
			t.Errorf("Play(StopAfter %d) = nil, want an error", stopAfter)
		}
		if g.Fingerprint() != before || stats != (sim.Stats{}) {
			t.Errorf("after Play(StopAfter %d), turn %d, stats = %+v, want the game as it was and nothing counted", stopAfter, g.Turn(), stats)
		}
	}
}

// TestPlayAnswersTheChoicesOfItsLastActBeforeItStops checks that a game left at a limit waits for no choice of the act that reached it: passing priority in the end step of the turn
// to stop after leads to the next upkeep, where a triggered ability waits for its target (603.3d), which Play answers before it stops.
func TestPlayAnswersTheChoicesOfItsLastActBeforeItStops(t *testing.T) {
	t.Parallel()

	shrine := model.Permanent(model.CopiableValues{Name: "Shrine of Greetings", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(1, players...) })),
	}})
	catalog, err := engine.NewCatalog(append(cards.All(), shrine)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	s := agentStart(model.StepEnd, owned(1, "Shrine of Greetings")...)
	g := agentGameOf(t, catalog, s)
	g.SetChooser(waitingChooser{})

	var stats sim.Stats
	if err := sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: s.Turn}, &stats); err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	q, _ := g.Question()
	if g.Turn() != s.Turn+1 || q.Kind != engine.QuestionKindPriority || stats.Answers != 1 {
		t.Errorf("after Play() on turn %d, Question() = %+v with %d answers, want a question of priority on turn %d after 1 answer", g.Turn(), q, stats.Answers, s.Turn+1)
	}
}

// illegalChooser answers every choice with an option there is none of.
type illegalChooser struct{}

func (illegalChooser) Choose(engine.PlayerView, choices.Choice) (chosen []int, now bool) {
	return []int{-1}, true
}

// TestPlayReturnsAChoosersIllegalAnswer checks that a game played with no check of its Chooser's answers ([engine.Checks.Choices]) returns the first that isn't legal (#607):
// player 0, with nine Counterspells they can't cast, is asked at cleanup to discard down to seven (514.1). A clone played ahead meets the answer before the game does.
func TestPlayReturnsAChoosersIllegalAnswer(t *testing.T) {
	t.Parallel()

	for name, rolloutEvery := range map[string]int{"in the game": 0, "in a clone played ahead": 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := agentStart(model.StepPrecombatMain, owned(0, "Grizzly Bears")...)
			s.Players[0].Hand = times(9, "Counterspell")
			g, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Chooser: illegalChooser{}}, s)
			if err != nil {
				t.Fatalf("NewGameAt() returned unexpected error: %v", err)
			}

			err = sim.Play(g, sim.PlayOptions{Seed: 1, StopAfter: s.Turn + 2, RolloutEvery: rolloutEvery}, nil)
			if !errors.Is(err, engine.ErrIllegalChoice) {
				t.Errorf("Play(a game whose chooser answers illegally) = %v, want %v", err, engine.ErrIllegalChoice)
			}
			if g.Turn() > s.Turn+1 {
				t.Errorf("after Play, turn %d, want the game left at the fault, on turn %d at the latest", g.Turn(), s.Turn+1)
			}
		})
	}
}

// waitingChooser makes no choice at once: the game waits for each.
type waitingChooser struct{}

func (waitingChooser) Choose(engine.PlayerView, choices.Choice) (chosen []int, now bool) {
	return nil, false
}
