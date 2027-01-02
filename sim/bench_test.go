package sim_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// BenchmarkGame plays whole Commander games to their end, one per iteration, each of the next seed, by the agent of package sim, the way a simulator that judges decks does (#106):
// with the game cloned as every third turn begins and the clone played to the end of that turn, with the choices made at once or waited for and then made.
// An iteration is a game, from the opening hands to the last player left or the turn cap; the metrics are per game. Only the game is timed, not the decks.
// The games are those of seeds 0 to N-1 with the decks of simulatedDecks, the seed of a game also being that of the agent's choices: compare two runs at the same -benchtime=Nx,
// where equal acts/game and turns/game show the same games were played. The metrics after refusedCasts/game are, per game, the choices of spells the game refused as the player couldn't pay their mana (unpayableChoices, #222), the abilities activated and those the game refused (activations, refusedActivations), the cards suspended and those the game refused (suspends, refusedSuspends), the acts made with a spell or ability on the stack (responses),
// the modes chosen past the first ones needed (otherModes), the spells and abilities cast with an X above its least value (largerX), the attackers, those of them on a planeswalker, and the blockers
// (attackers, attackersOnWalkers, blockers), and the declarations of attackers and blockers (refusedAttacks, refusedBlocks).
// In the variants with clones they include what the agent did in the clones, whose acts are counted apart in cloneActs/game (#199). The first refusal of each game is logged with its error.
func BenchmarkGame(b *testing.B) {
	decks := mustSimulatedDecks(b)
	for _, test := range []struct {
		name         string
		waits        bool
		rolloutEvery int
	}{
		{"no_clones", false, 0},
		{"clones", false, 3},
		{"clones_and_waiting", true, 3},
		{"waiting_without_clones", true, 0},
	} {
		b.Run(test.name, func(b *testing.B) {
			var total sim.Stats
			var turns, finished int
			b.ReportAllocs()
			for seed := uint64(0); b.Loop(); seed++ {
				g := mustNewSimulatedGame(b, seed, decks, test.waits, engine.Checks{})
				var stats sim.Stats
				if err := sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: simulationTurnLimit, RolloutEvery: test.rolloutEvery}, &stats); err != nil {
					b.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
				}
				turns += g.Turn()
				if g.IsOver() {
					finished++
				}
				total.Add(stats)
				if stats.FirstRefusal != nil {
					b.Logf("seed %d: the game refused: %v", seed, stats.FirstRefusal)
				}
			}
			games := float64(b.N)
			b.ReportMetric(float64(turns)/games, "turns/game")
			b.ReportMetric(float64(total.Acts)/games, "acts/game")
			b.ReportMetric(float64(finished)/games, "finished/game")
			b.ReportMetric(float64(total.Clones)/games, "clones/game")
			b.ReportMetric(float64(total.CloneActs)/games, "cloneActs/game")
			b.ReportMetric(float64(total.Choices)/games, "choices/game")
			b.ReportMetric(float64(total.RefusedCasts)/games, "refusedCasts/game")
			b.ReportMetric(float64(total.UnpayableChoices)/games, "unpayableChoices/game")
			b.ReportMetric(float64(total.Activations)/games, "activations/game")
			b.ReportMetric(float64(total.RefusedActivations)/games, "refusedActivations/game")
			b.ReportMetric(float64(total.Suspends)/games, "suspends/game")
			b.ReportMetric(float64(total.RefusedSuspends)/games, "refusedSuspends/game")
			b.ReportMetric(float64(total.Responses)/games, "responses/game")
			b.ReportMetric(float64(total.OtherModes)/games, "otherModes/game")
			b.ReportMetric(float64(total.LargerX)/games, "largerX/game")
			b.ReportMetric(float64(total.Attackers)/games, "attackers/game")
			b.ReportMetric(float64(total.AttackersOnWalkers)/games, "attackersOnWalkers/game")
			b.ReportMetric(float64(total.Blockers)/games, "blockers/game")
			b.ReportMetric(float64(total.RefusedAttacks)/games, "refusedAttacks/game")
			b.ReportMetric(float64(total.RefusedBlocks)/games, "refusedBlocks/game")
		})
	}
}

// BenchmarkActionsMidGame lists what the active player can do in their precombat main phase in four games of [BenchmarkGame] at turn 21,
// those of seeds 0 to 3 played by its agent to the end of turn 20, then passed to that main phase: an op lists them once in each game.
// It measures [engine.Game.Actions] alone on the boards and hands a simulator meets, which the agent asks about at every act (#106), in the steady state:
// the game doesn't change between ops, so the caches of the battlefield's table and summary are read, not computed. Its actions/op, the actions listed in the four games,
// tells two runs measured the same boards.
func BenchmarkActionsMidGame(b *testing.B) {
	decks := mustSimulatedDecks(b)
	var games []*engine.Game
	for seed := range uint64(4) {
		g := mustNewSimulatedGame(b, seed, decks, false, engine.Checks{})
		if err := sim.Play(g, sim.PlayOptions{Seed: seed, StopAfter: 20}, nil); err != nil {
			b.Fatalf("seed %d: Play() returned unexpected error: %v", seed, err)
		}
		for range 100 {
			if q, _ := g.Question(); q.Kind == engine.QuestionKindPriority && q.Player == g.ActivePlayer() && g.Step() == model.StepPrecombatMain {
				break
			}
			mustPass(b, g, waitedOn(g))
			if q, _ := g.Question(); q.Kind == engine.QuestionKindChoice {
				b.Fatalf("seed %d: the game waits for a choice, which its default chooser makes at once", seed)
			}
		}
		if q, _ := g.Question(); q.Kind != engine.QuestionKindPriority || q.Player != g.ActivePlayer() || g.Step() != model.StepPrecombatMain {
			b.Fatalf("seed %d: turn %d, step %v: the active player doesn't have priority in their precombat main phase", seed, g.Turn(), g.Step())
		}
		games = append(games, g)
	}
	listed := 0
	b.ReportAllocs()
	for b.Loop() {
		listed = 0
		for _, g := range games {
			listed += len(g.Actions(g.ActivePlayer()))
		}
	}
	b.ReportMetric(float64(listed), "actions/op")
}
