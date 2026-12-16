package sim_test

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/sim"
)

// This file plays whole Commander games by the agent of package sim, whose random choices are those of the game's seed, with clones of the game played ahead.
// BenchmarkGame (bench_test.go) measures them (#106); TestSimulatedGameComesToItsEnd checks that a game of decks of its own, the regression game, is played to its end, and TestSimulatedGames, which the daily simulation runs, plays BenchmarkGame's games of other seeds.
//
// Three engine bugs found by playing. #133: a cast refused after a choice the game waited for left the game waiting; it is fixed, and the decks hold cards with Phyrexian mana.
// #134: a cast that [engine.Action.Payable] allowed was refused by paying with priority; it is fixed, and the agent counts the casts the game still refuses (refusedCasts).
// #218: a spell whose additional cost sacrifices or chooses an object, as Embrace Oblivion's and Close Encounter's, was listed payable when there was none to name; it is fixed, and was most of refusedCasts.
// #222 was the agent's: it chose targets whose total cost it couldn't pay, as Charix, the Raging Isle, which a spell targeting costs {2} more, and the game rightly refused the cast; it now asks [engine.Game.CastCost] first.

// mustNewSimulatedGame starts the Commander game of the seed between players with the decks, checked as given, whose chooser is the default one, or waits for every choice.
func mustNewSimulatedGame(tb testing.TB, seed uint64, decks []engine.Deck, waits bool, checks engine.Checks) *engine.Game {
	tb.Helper()

	cfg := engine.Config{Format: engine.FormatCommander, Seed: seed, Catalog: mustCatalog(tb), Checks: checks}
	if waits {
		cfg.Chooser = deferring{}
	}
	g, err := engine.NewGame(cfg, decks)
	if err != nil {
		tb.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	return g
}

// deferring has every choice waited for, as a simulator that answers them itself does: the game then does again the acts it kept (see [engine.Game.Answer]).
type deferring struct{}

func (deferring) Choose(*engine.Game, engine.Choice) (chosen []int, now bool) { return nil, false }

// The kinds of what goes wrong in a simulated game, each the first word of its fault: the daily simulation's reporter (cmd/simulation-report) titles its issues with it.
const (
	faultPanic         = "panic"          // the play panicked; the fault holds the stack
	faultCheck         = "check"          // a check of the game told of something during the play ([engine.Checks.Report]); the fault holds the stack it was told from
	faultError         = "error"          // play returned an error
	faultUnfinished    = "unfinished"     // more than one player is still in the game after simulationTurnLimit: a loop, or an engine limit
	faultRefusedAttack = "refused-attack" // the game refused a declaration of attackers the agent chose
	faultDiverged      = "diverged"       // the game with clones played ahead came to another game than without them
)

// simulationTurnLimit is the turn after which the simulated games of the tests and BenchmarkGame's are left as they are: beyond the turns most games of decks that attack last,
// so that a game that reaches it is a long one, or one that doesn't come to an end (an engine limit, or a loop).
const simulationTurnLimit = 80

// simulationRolloutEvery is how often the simulated games of the tests are cloned and the clone played ahead, in turns, as BenchmarkGame's clones variants do.
const simulationRolloutEvery = 3

// simulationCheckEvery is how many reads from each cache and fast path TestSimulatedGames's games make for each one they check ([engine.Checks.RecomputeEvery]).
// The count begins as the game does, the reads of its opening hands included.
// A game of four players reads the cached table some 500 times for each time it computes it, so that checking each read made its games tens of times slower.
// Measured before #248, with the layer cache the one cache checked, on seeds 1000 to 1015 at GOMAXPROCS=2, checking one read in 64 had them take about twice the time they took checking none (94 s against 44 s), one in 256 1.3 to 1.5 times;
// and with the cache left stale, by dropping the call that tells it of a change where counters are put, a permanent leaves the battlefield or effects end,
// one in 16, 64 and 256 failed the same seeds: a stale table stays so read after read, until the next change the cache is told of.
const simulationCheckEvery = 64

// simulationFault is what went wrong in a simulated game: its kind, and what the test reports of it after the kind.
type simulationFault struct {
	kind   string
	detail string
}

func (f simulationFault) String() string { return f.kind + ": " + f.detail }

// simulatedRun is a play of a simulated game: the game as the play left it, what was done in it, and what its checks told, or else the panic or error that stopped the play, nil if neither.
type simulatedRun struct {
	game    *engine.Game
	stats   sim.Stats
	stopped *simulationFault
}

// simulatedGame is the game of a seed played twice by the agent, in a game that waits for each choice: alone, and with a clone played ahead every simulationRolloutEvery turns.
type simulatedGame struct {
	alone, withClones simulatedRun
}

// playSimulatedGame plays the game of the seed between players with the decks, alone and then with clones, checking the cards' data as their abilities create it in both,
// of which a game that doesn't check it leaves out what can't be created without a word ([engine.Checks.Cards]), and one read in checkEvery from each cache and fast path
// ([engine.Checks.RecomputeEvery]) in the game with clones, and in the game alone only when it is played again as it stopped ([playAlone]);
// the game with clones isn't played if the game alone was stopped.
// The game alone is the one the game with clones must come to, and the game with clones reads the same states with the same counts of reads, a clone counting its own:
// checking the game alone's reads too would check them twice, which made the regression game take about twice as long.
// What a check tells is the fault of the play, of kind check, with the stack it was told from, logged as it is told; the game goes on as it would unchecked (#248).
func playSimulatedGame(tb testing.TB, seed uint64, decks []engine.Deck, checkEvery int) simulatedGame {
	tb.Helper()

	run := func(variant string, rolloutEvery, every int) simulatedRun {
		var g *engine.Game
		var stats sim.Stats
		stopped := checkedPlay(tb, variant, every, func(checks engine.Checks) error {
			g = mustNewSimulatedGame(tb, seed, decks, true, checks)
			return sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: simulationTurnLimit, RolloutEvery: rolloutEvery}, &stats)
		})
		return simulatedRun{game: g, stats: stats, stopped: stopped}
	}
	game := simulatedGame{alone: playAlone(func(every int) simulatedRun { return run("alone", 0, every) }, checkEvery)}
	if game.alone.stopped == nil {
		game.withClones = run(fmt.Sprintf("with a clone every %d turns", simulationRolloutEvery), simulationRolloutEvery, checkEvery)
	}
	return game
}

// playAlone plays the game alone by play, which plays it with one read in the count it is given from each cache and fast path checked, first with none checked;
// a play a panic or an error stopped is played again with one read in checkEvery checked, which the seed makes the same game, and takes the stop of that play if its checks told of something:
// a stale read the panic or the error follows from is then the fault, of kind check, with the stack it was read from, as when the game alone was checked all along.
func playAlone(play func(checkEvery int) simulatedRun, checkEvery int) simulatedRun {
	alone := play(0)
	if alone.stopped == nil || alone.stopped.kind == faultCheck {
		return alone
	}
	if again := play(checkEvery); again.stopped != nil && again.stopped.kind == faultCheck {
		return again
	}
	return alone
}

// checkedPlay plays the game variant, which play starts with the checks it is given and plays: the cards' data checked as their abilities create it, and one read in checkEvery
// from each cache and fast path ([engine.Checks.RecomputeEvery]), none if checkEvery is 0; and returns what stopped it, what the checks told first, as a fault of kind check, ahead of a panic or an error after it,
// nil if the play went to its end with nothing told.
func checkedPlay(tb testing.TB, variant string, checkEvery int, play func(engine.Checks) error) *simulationFault {
	tb.Helper()

	told := &finding{tb: tb}
	checks := engine.Checks{Cards: true, RecomputeEvery: checkEvery, Report: told.report}
	return told.stoppedBy(variant, played(variant, func() error { return play(checks) }))
}

// finding is what the checks of a simulated game tell ([engine.Checks.Report]): the first, with the stack it was told from, which the test's log shows as it is told,
// so that a game that hangs after it doesn't lose it. What they tell after it is dropped, as the game goes on as it would unchecked.
// Its report is safe for the clones of the game, which share it.
type finding struct {
	tb    testing.TB
	mu    sync.Mutex
	err   error
	stack []byte
}

// report keeps the first of what the checks tell, with its stack, and logs it, the stack first.
func (f *finding) report(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return
	}
	f.err, f.stack = err, debug.Stack()
	f.tb.Logf("%s\na check of the game told: %v", bytes.TrimSuffix(f.stack, []byte("\n")), err) // the error last, which the end of the log the daily simulation's issues give keeps
}

// stoppedBy returns what stopped the play of the game variant, which stopped, if it did, as the stop says: what the checks told, as a fault of kind check, if they told of something,
// as a panic or an error after it most likely follows from it; the stop otherwise. What the checks tell after it is called is not in what it returns.
func (f *finding) stoppedBy(variant string, stopped *simulationFault) *simulationFault {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err == nil {
		return stopped
	}
	return &simulationFault{kind: faultCheck, detail: fmt.Sprintf("playing the game %s: %v\n%s", variant, f.err, f.stack)}
}

// played runs the play of the game, and returns what stopped it: a panic, recovered and reported with its stack, or the error the play returned; nil if it went to its end.
func played(variant string, play func() error) (stopped *simulationFault) {
	defer func() {
		if r := recover(); r != nil {
			stopped = &simulationFault{kind: faultPanic, detail: fmt.Sprintf("playing the game %s: %v\n%s", variant, r, debug.Stack())}
		}
	}()
	if err := play(); err != nil {
		return &simulationFault{kind: faultError, detail: fmt.Sprintf("playing the game %s: %v", variant, err)}
	}
	return nil
}

// recovered returns the faults of the simulation of a seed, or the panic that stopped it out of the play of its game, as in setting the game up or judging it,
// recovered and reported with its stack, so that a panic fails the seed and not the run of every seed.
func recovered(simulate func() []simulationFault) (faults []simulationFault) {
	defer func() {
		if r := recover(); r != nil {
			faults = []simulationFault{{kind: faultPanic, detail: fmt.Sprintf("simulating the game: %v\n%s", r, debug.Stack())}}
		}
	}()
	return simulate()
}

// faults returns what went wrong in the game: what stopped a play, the game alone's first, the other then left unjudged;
// otherwise a game alone that didn't come to its end, a declaration of attackers refused in either play, and a game with clones that came to another game than alone.
// Menace refuses declarations of blockers, which the agent then makes with none: only a refused declaration of attackers is a fault.
func (sg simulatedGame) faults() []simulationFault {
	for _, run := range []simulatedRun{sg.alone, sg.withClones} {
		if run.stopped != nil {
			return []simulationFault{*run.stopped}
		}
	}
	var faults []simulationFault
	if g := sg.alone.game; alive(g) > 1 {
		faults = append(faults, simulationFault{kind: faultUnfinished, detail: fmt.Sprintf("%d players are still in the game alone on turn %d, want it to have come to an end", alive(g), g.Turn())})
	}
	if alone, clones := sg.alone.stats, sg.withClones.stats; alone.RefusedAttacks != 0 || clones.RefusedAttacks != 0 {
		faults = append(faults, simulationFault{kind: faultRefusedAttack, detail: fmt.Sprintf("declarations of attackers refused = %d alone and %d with clones, want none, the first refusal being %v",
			alone.RefusedAttacks, clones.RefusedAttacks, cmp.Or(alone.FirstRefusal, clones.FirstRefusal))})
	}
	if got, want := sg.withClones.game.Fingerprint(), sg.alone.game.Fingerprint(); got != want {
		faults = append(faults, simulationFault{kind: faultDiverged, detail: fmt.Sprintf("the game with clones played ahead came to another game than alone on turn %d\n%s\nwant\n%s", sg.withClones.game.Turn(), got, want)})
	}
	return faults
}

// logFirstRefusals logs the first of what the game refused of the agent's choices in each play, which isn't a fault (see sim.Stats.RefusedCasts) but a lead.
func logFirstRefusals(tb testing.TB, game simulatedGame) {
	tb.Helper()

	if err := game.alone.stats.FirstRefusal; err != nil {
		tb.Logf("alone, the game refused: %v", err)
	}
	if err := game.withClones.stats.FirstRefusal; err != nil {
		tb.Logf("with clones, the game refused: %v", err)
	}
}

// TestSimulatedGameComesToItsEnd plays the regression game to its end: a seeded game between regressionDecks, the same game with and without clones played ahead, in a game that waits for each choice (#106).
// The game with clones checks each read from each cache and fast path, which is slow, so it is a small one, of two players with 40-card decks, as it is the one whole game whose clones are compared with it in every run.
// The game changes when how its cards are played or the agent's policy changes, which is what it is there to show, but not when BenchmarkGame's decks do.
// Its seed is 23: of seeds 0 to 30, the game of 23 is one of the fastest (1.7 s on a developer's machine) whose game without clones casts, activates, attacks and blocks, several times each,
// and is won by damage, and whose declarations of attackers the game accepts; what the agent chooses of the rest is checked by the tests of the agent,
// from positions that fix it: responses, modes past the first, attacks on a planeswalker (#199).
func TestSimulatedGameComesToItsEnd(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("plays whole games, which takes seconds")
	}

	const seed = 23 // a game that casts, activates, attacks and blocks and is won by damage
	game := playSimulatedGame(t, seed, regressionDecks[:], 1)
	logFirstRefusals(t, game)
	faults := game.faults()
	for _, f := range faults {
		t.Error(f)
	}
	if len(faults) > 0 {
		t.FailNow() // what follows reads a game played to its end
	}

	g, own, stats := game.withClones.game, game.alone.stats, game.withClones.stats
	if _, won := g.Winner(); !won {
		t.Errorf("the game ended in a draw, want a winner")
	}
	if !lostByDamage(g) {
		t.Errorf("no player has lost with no life left, want the game to be won by damage, not by decking")
	}
	// The game itself, without its clones, casts, activates, attacks and blocks (#199).
	for _, kind := range []struct {
		name string
		n    int
	}{
		{"casts", own.Casts},
		{"activations", own.Activations},
		{"attackers", own.Attackers},
		{"blockers", own.Blockers},
	} {
		if kind.n == 0 {
			t.Errorf("the game without clones played no %s, want some", kind.name)
		}
	}
	if stats.Clones == 0 || stats.CloneActs == 0 {
		t.Errorf("played %d clones for %d acts, want some", stats.Clones, stats.CloneActs)
	}
	if stats.Answers == 0 {
		t.Errorf("answered %d choices, want the game to have waited for some", stats.Answers)
	}
}

// TestSimulatedGames plays BenchmarkGame's games of other seeds, as many as MTG_SIMULATION_SEEDS says from the seed MTG_SIMULATION_FIRST_SEED (0 if unset), each in a subtest named after its seed,
// and fails a seed whose game has a fault: four players with simulatedDecks, the game played alone and with clones, checked as the regression game is (see simulatedGame.faults),
// but for its caches and fast paths, of which it checks one read in simulationCheckEvery.
// It is skipped unless MTG_SIMULATION_SEEDS is set: random seeds find faults that have nothing to do with the change at hand, so they are played by the daily simulation
// (.github/workflows/simulation.yml), whose reporter (cmd/simulation-report) opens an issue per fault, titled by its kind. What the games did over all seeds is logged.
// docs/testing.md says how to play the game of a seed again, and the reporter's issues say it of the seeds they name.
func TestSimulatedGames(t *testing.T) {
	t.Parallel()

	n, first, err := simulationSeeds(os.Getenv("MTG_SIMULATION_SEEDS"), os.Getenv("MTG_SIMULATION_FIRST_SEED"))
	if err != nil {
		t.Fatalf("reading the variables of the simulation: %v", err)
	}
	if n == 0 || testing.Short() {
		t.Skip("plays whole games of random seeds, which the daily simulation does: set MTG_SIMULATION_SEEDS to play them")
	}

	decks := mustSimulatedDecks(t)
	var mu sync.Mutex
	var total sim.Stats
	t.Cleanup(func() { // after the games of every seed
		t.Logf("over %d games without clones: %d casts, %d activations, %d attackers, %d blockers; %d casts refused, %d choices of spells dropped as unpayable",
			n, total.Casts, total.Activations, total.Attackers, total.Blockers, total.RefusedCasts, total.UnpayableChoices)
	})
	for seed := first; seed < first+n; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			t.Parallel()

			faults := recovered(func() []simulationFault {
				game := playSimulatedGame(t, seed, decks, simulationCheckEvery)
				logFirstRefusals(t, game)
				mu.Lock()
				total.Add(game.alone.stats)
				mu.Unlock()
				return game.faults()
			})
			for _, f := range faults {
				t.Error(f)
			}
		})
	}
}

// simulationSeeds reads the variables of the daily simulation: how many games it plays, none if unset, and the seed of the first, 0 if unset;
// set, they must name at least one game, and no seed past the last one.
func simulationSeeds(seeds, first string) (n, from uint64, err error) {
	if seeds == "" {
		return 0, 0, nil
	}
	if n, err = strconv.ParseUint(seeds, 10, 64); err != nil {
		return 0, 0, fmt.Errorf("MTG_SIMULATION_SEEDS: %w", err)
	}
	if n == 0 {
		return 0, 0, errors.New("MTG_SIMULATION_SEEDS is 0, want at least one game")
	}
	if first != "" {
		if from, err = strconv.ParseUint(first, 10, 64); err != nil {
			return 0, 0, fmt.Errorf("MTG_SIMULATION_FIRST_SEED: %w", err)
		}
	}
	if n > math.MaxUint64-from {
		return 0, 0, fmt.Errorf("MTG_SIMULATION_FIRST_SEED %d leaves fewer than MTG_SIMULATION_SEEDS %d seeds up to the last one", from, n)
	}
	return n, from, nil
}

// TestChecksDontChangeTheGame checks that a game played with every check comes to the same game as with none (#248): the checks observe the game, so that a checked test game
// tells of the unchecked games consumers play. The regression game's first turns are played twice by the agent, waiting for each choice.
func TestChecksDontChangeTheGame(t *testing.T) {
	t.Parallel()

	const seed, turns = 23, 6
	play := func(checks engine.Checks) *engine.Game {
		g := mustNewSimulatedGame(t, seed, regressionDecks[:], true, checks)
		if err := sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: turns}, nil); err != nil {
			t.Fatalf("play() returned unexpected error: %v", err)
		}
		return g
	}
	unchecked := play(engine.Checks{})
	checked := play(engine.Checks{Replay: true, Cards: true, RecomputeEvery: 1, Report: testReport(t)})

	if unchecked.Turn() <= turns {
		t.Fatalf("the game ended on turn %d, want it played past turn %d", unchecked.Turn(), turns)
	}
	if got, want := checked.Fingerprint(), unchecked.Fingerprint(); got != want {
		t.Errorf("the game with every check came to\n%s\nwant, as with none,\n%s", got, want)
	}
}

// alive returns the players who haven't lost: the game has come to its end when one is left, or none, as for [sim.Play].
func alive(g *engine.Game) (n int) {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			n++
		}
	}
	return n
}

// lostByDamage reports whether a player has lost the game with no life left.
func lostByDamage(g *engine.Game) bool {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if g.HasLost(p) && g.Life(p) <= 0 {
			return true
		}
	}
	return false
}

// TestSimulatedGameFaults gives the checks of a simulated game plays of every kind, and checks the kinds of the faults it reports,
// the first word of each, which the daily simulation's reporter (cmd/simulation-report) titles its issues with.
func TestSimulatedGameFaults(t *testing.T) {
	t.Parallel()

	// going is a game that goes on; won is a game that player 0 has won, the other players having no life left; won again is the same game, and another one that player 0 has won with a creature more.
	going := func(t *testing.T) *engine.Game {
		t.Helper()

		return agentGame(t, agentStart(engine.StepPrecombatMain))
	}
	wonWith := func(battlefield ...engine.Permanent) func(*testing.T) *engine.Game {
		return func(t *testing.T) *engine.Game {
			t.Helper()

			s := agentStart(engine.StepPrecombatMain, battlefield...)
			for p := 1; p < len(s.Players); p++ {
				s.Players[p].Life = 0
			}
			return agentGame(t, s)
		}
	}
	won, wonWithACreature := wonWith(), wonWith(engine.Permanent{Card: "Grizzly Bears"})
	stopped := &simulationFault{kind: faultError, detail: "playing the game: refused"}

	for _, test := range []struct {
		name              string
		alone, withClones func(*testing.T) *engine.Game
		aloneStats        sim.Stats
		clonesStats       sim.Stats
		aloneStopped      *simulationFault
		clonesStopped     *simulationFault
		want              []string
	}{
		{name: "sound", alone: won, withClones: won},
		{name: "unfinished", alone: going, withClones: going, want: []string{faultUnfinished}},
		{name: "refused_attack_alone", alone: won, withClones: won, aloneStats: sim.Stats{RefusedAttacks: 1}, want: []string{faultRefusedAttack}},
		{name: "refused_attack_with_clones", alone: won, withClones: won, clonesStats: sim.Stats{RefusedAttacks: 2}, want: []string{faultRefusedAttack}},
		{name: "refused_blocks", alone: won, withClones: won, aloneStats: sim.Stats{RefusedBlocks: 1}},
		{name: "diverged", alone: won, withClones: wonWithACreature, want: []string{faultDiverged}},
		{name: "unfinished_and_diverged", alone: going, withClones: won, want: []string{faultUnfinished, faultDiverged}},
		{name: "stopped_alone", alone: going, withClones: won, aloneStopped: stopped, want: []string{faultError}},
		{name: "stopped_with_clones", alone: going, withClones: won, clonesStopped: stopped, want: []string{faultError}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			game := simulatedGame{
				alone:      simulatedRun{game: test.alone(t), stats: test.aloneStats, stopped: test.aloneStopped},
				withClones: simulatedRun{game: test.withClones(t), stats: test.clonesStats, stopped: test.clonesStopped},
			}
			var got []string
			for _, f := range game.faults() {
				got = append(got, f.kind)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("faults() of kinds %q, want %q", got, test.want)
			}
		})
	}
}

// TestPlayedStops checks what stops the play of a simulated game: a panic, recovered and reported with the stack of the function that panicked, or an error; and nothing for a game played to its end.
func TestPlayedStops(t *testing.T) {
	t.Parallel()

	panicking := func() error { panic("a stale cache") } //nolint:forbidigo // the panic the test recovers
	if got := played("alone", panicking); got == nil || got.kind != faultPanic || !strings.Contains(got.detail, "TestPlayedStops") {
		t.Errorf("played(a panicking play) = %+v, want a fault of kind %q with the stack of TestPlayedStops", got, faultPanic)
	}
	failing := func() error { return errors.New("the game neither ended nor let a player act") }
	if got := played("alone", failing); got == nil || got.kind != faultError {
		t.Errorf("played(a play that returns an error) = %+v, want a fault of kind %q", got, faultError)
	}
	if got := played("alone", func() error { return nil }); got != nil {
		t.Errorf("played(a play to the end) = %+v, want nil", got)
	}
}

// TestRecoveredStops checks that a panic anywhere in the simulation of a seed, out of the play of its game too, as in setting the game up or judging it,
// is reported as a fault of kind panic with the stack of the function that panicked, so that the other seeds go on and the reporter reads it; and that the faults are returned otherwise.
func TestRecoveredStops(t *testing.T) {
	t.Parallel()

	judging := func() []simulationFault { panic("a game judged that wasn't played") } //nolint:forbidigo // the panic the test recovers, out of played
	if got := recovered(judging); len(got) != 1 || got[0].kind != faultPanic || !strings.Contains(got[0].detail, "TestRecoveredStops") {
		t.Errorf("recovered(a panicking simulation) = %+v, want one fault of kind %q with the stack of TestRecoveredStops", got, faultPanic)
	}
	want := []simulationFault{{kind: faultUnfinished, detail: "on turn 40"}}
	if got := recovered(func() []simulationFault { return want }); !slices.Equal(got, want) {
		t.Errorf("recovered(a simulation with faults) = %+v, want %+v", got, want)
	}
}

// TestFindingKeepsTheFirst checks what is kept of what a simulated game's checks tell ([engine.Checks.Report], #248): the first, with the stack of the function that told it,
// logged as it is told, the report after the stack, so that a game that hangs after it doesn't lose it from the end of its log; and not what they tell after it, as the game goes on as it would unchecked.
func TestFindingKeepsTheFirst(t *testing.T) {
	t.Parallel()

	log := &loggingTB{TB: t}
	told := &finding{tb: log}
	tellStale := func() { told.report(errors.New("a stale table")) }
	tellStale()
	told.report(errors.New("a second stale table"))

	got := told.stoppedBy("alone", nil)
	if got == nil || got.kind != faultCheck || !strings.Contains(got.detail, "a stale table") || strings.Contains(got.detail, "a second") || !strings.Contains(got.detail, "TestFindingKeepsTheFirst") {
		t.Errorf("stoppedBy(alone, nil) after two reports = %+v, want a fault of kind %q of the first, with the stack of TestFindingKeepsTheFirst", got, faultCheck)
	}
	if len(log.logs) != 1 || !strings.Contains(log.logs[0], "TestFindingKeepsTheFirst") || !strings.HasSuffix(log.logs[0], "a check of the game told: a stale table") {
		t.Errorf("logged %q, want the first report alone, with its stack, the report last", log.logs)
	}
}

// loggingTB keeps what is logged to it.
type loggingTB struct {
	testing.TB

	logs []string
}

func (l *loggingTB) Logf(format string, args ...any) {
	l.logs = append(l.logs, fmt.Sprintf(format, args...))
}

// TestFindingStopsThePlay checks what stopped the play of a simulated game (#248): what its checks told during it, if they told of something, rather than a panic or an error after it,
// which most likely follows from it; the panic or error otherwise, and nothing for a play that went to its end with nothing told.
func TestFindingStopsThePlay(t *testing.T) {
	t.Parallel()

	stopped := &simulationFault{kind: faultError, detail: "playing the game alone: the game neither ended nor let a player act"}
	for _, test := range []struct {
		name     string
		told     bool
		stopped  *simulationFault
		wantKind string // "" for nothing
	}{
		{name: "nothing"},
		{name: "stopped", stopped: stopped, wantKind: faultError},
		{name: "told", told: true, wantKind: faultCheck},
		{name: "told_then_stopped", told: true, stopped: stopped, wantKind: faultCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			told := &finding{tb: t}
			if test.told {
				told.report(errors.New("a stale table"))
			}
			got := told.stoppedBy("alone", test.stopped)
			var kind string
			if got != nil {
				kind = got.kind
			}
			if kind != test.wantKind {
				t.Errorf("stoppedBy(alone, %+v) = %+v, want kind %q (\"\" for none)", test.stopped, got, test.wantKind)
			}
		})
	}
}

// TestPlayAloneReplaysAStopWithTheChecks checks that a game alone, played with its caches unchecked, that a panic or an error stops is played again with one read in checkEvery checked,
// and takes that play's stop when its checks told of something, so that a stale read that led to the stop is reported as what it is, with its stack, as when the game alone was checked.
func TestPlayAloneReplaysAStopWithTheChecks(t *testing.T) {
	t.Parallel()

	panicked := &simulationFault{kind: faultPanic, detail: "playing the game alone: index out of range"}
	failed := &simulationFault{kind: faultError, detail: "playing the game alone: refused"}
	panickedAgain := &simulationFault{kind: faultPanic, detail: "playing the game alone: index out of range"}
	told := &simulationFault{kind: faultCheck, detail: "playing the game alone: a stale table"}
	for _, test := range []struct {
		name               string
		unchecked, checked *simulationFault // the stops of the play with the caches unchecked and with one read in checkEvery checked
		want               *simulationFault
		wantPlays          []int // the checkEvery of each play, in order
	}{
		{name: "to its end", want: nil, wantPlays: []int{0}},
		{name: "told by the checks it plays with", unchecked: told, want: told, wantPlays: []int{0}},
		{name: "panic the checks tell the cause of", unchecked: panicked, checked: told, want: told, wantPlays: []int{0, simulationCheckEvery}},
		{name: "error the checks tell the cause of", unchecked: failed, checked: told, want: told, wantPlays: []int{0, simulationCheckEvery}},
		{name: "panic the checks tell nothing of", unchecked: panicked, checked: panickedAgain, want: panicked, wantPlays: []int{0, simulationCheckEvery}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var plays []int
			got := playAlone(func(checkEvery int) simulatedRun {
				plays = append(plays, checkEvery)
				if checkEvery == 0 {
					return simulatedRun{stopped: test.unchecked}
				}
				return simulatedRun{stopped: test.checked}
			}, simulationCheckEvery)
			if got.stopped != test.want {
				t.Errorf("playAlone(stopped by %v, then %v) stopped by %v, want %v", test.unchecked, test.checked, got.stopped, test.want)
			}
			if !slices.Equal(plays, test.wantPlays) {
				t.Errorf("playAlone(stopped by %v) played with checkEvery %v, want %v", test.unchecked, plays, test.wantPlays)
			}
		})
	}
}

// TestCheckedPlayStopsOnWhatTheChecksTell checks that a simulated game is played with the cards' data checked and one read in checkEvery from each cache and fast path,
// and that what its checks tell during the play is its fault, of kind check, so that the daily simulation reports it (#248, #261).
func TestCheckedPlayStopsOnWhatTheChecksTell(t *testing.T) {
	t.Parallel()

	var given engine.Checks
	got := checkedPlay(t, "alone", simulationCheckEvery, func(checks engine.Checks) error {
		given = checks
		checks.Report(errors.New("a stale table"))
		return nil
	})
	if !given.Cards || given.RecomputeEvery != simulationCheckEvery || given.Replay {
		t.Errorf("checkedPlay(every %d) played with %+v, want the cards and one read in %d checked", simulationCheckEvery, given, simulationCheckEvery)
	}
	if got == nil || got.kind != faultCheck || !strings.Contains(got.detail, "a stale table") {
		t.Errorf("checkedPlay(a play whose checks tell of a stale table) = %+v, want a fault of kind %q", got, faultCheck)
	}
}

// TestSimulationSeeds checks how the daily simulation's variables are read: how many games, none when unset, and the seed of the first, 0 when unset.
func TestSimulationSeeds(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		seeds     string
		first     string
		wantSeeds uint64
		wantFirst uint64
	}{
		{name: "unset", wantSeeds: 0, wantFirst: 0},
		{name: "seeds", seeds: "30", wantSeeds: 30, wantFirst: 0},
		{name: "seeds_from_a_first", seeds: "5", first: "16841234567", wantSeeds: 5, wantFirst: 16841234567},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			seeds, first, err := simulationSeeds(test.seeds, test.first)
			if err != nil {
				t.Fatalf("simulationSeeds(%q, %q) returned unexpected error: %v", test.seeds, test.first, err)
			}
			if seeds != test.wantSeeds || first != test.wantFirst {
				t.Errorf("simulationSeeds(%q, %q) = %d, %d, want %d, %d", test.seeds, test.first, seeds, first, test.wantSeeds, test.wantFirst)
			}
		})
	}
}

// TestSimulationSeedsRejectsWhatIsNotACount checks that variables of the daily simulation that aren't a count of games, at least one, from a first seed with as many after it,
// fail the test rather than play no game or other games.
func TestSimulationSeedsRejectsWhatIsNotACount(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		seeds string
		first string
	}{
		{name: "seeds", seeds: "many"},
		{name: "first", seeds: "5", first: "-1"},
		{name: "no_game", seeds: "0"},
		{name: "past_the_last_seed", seeds: "2", first: "18446744073709551615"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if seeds, first, err := simulationSeeds(test.seeds, test.first); err == nil {
				t.Errorf("simulationSeeds(%q, %q) = %d, %d, nil, want an error", test.seeds, test.first, seeds, first)
			}
		})
	}
}
