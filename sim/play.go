package sim

import (
	"cmp"
	"fmt"

	"mtg-engine/engine"
)

// DefaultStopAfter is the turn after which [Play] leaves a game when it is given none: far beyond the turns decks need to kill each other,
// so that a game that reaches it points at a game that doesn't come to an end (an engine limit, or a loop).
// A game need not come to an end: a loop with an optional action in it isn't a draw (104.4b), and a player who skips their draws or puts cards back into their library
// needn't lose by drawing (704.5b), so a game played with no turn to stop after might never return.
const DefaultStopAfter = 80

// PlayOptions are how [Play] plays a game.
type PlayOptions struct {
	// Seed makes the agent's choices, apart from the game's own randomness ([engine.Config.Seed]): the same game played with the same seed is the same game each time.
	Seed uint64
	// StopAfter is the turn after which the game is left as it is; 0 for DefaultStopAfter.
	StopAfter int
	// RolloutEvery has the game cloned as every turn that many begins, and the clone played to the end of the turn by a copy of the agent, as a simulator that looks ahead does; 0 for never.
	RolloutEvery int
}

// Play has the agent play every player of the game until it ends or a turn after StopAfter begins, answering as [engine.DefaultChooser] would the choices the game waits for,
// and adds to stats what the agent did, up to an error or a panic of the game too; a nil stats counts nothing. A game that neither ends nor lets a player act is an error, in a clone as in the game.
func Play(g *engine.Game, o PlayOptions, stats *Stats) error {
	s := newSimulation(o.Seed, cmp.Or(o.StopAfter, DefaultStopAfter), o.RolloutEvery)
	defer func() { // as the game panics too, what was done before is kept
		if stats != nil {
			stats.Add(s.stats)
		}
	}()
	return s.play(g)
}

// simulation plays a game by its agent, and counts what was done in stats.
type simulation struct {
	agent        *agent
	stopAfter    int // the turn after which the game is left as it is
	rolloutEvery int // the game is cloned as every turn that many begins, and the clone played to the end of the turn; 0 for never
	stats        Stats
}

// newSimulation returns a simulation whose agent's choices are those of the seed.
func newSimulation(seed uint64, stopAfter, rolloutEvery int) *simulation {
	s := &simulation{stopAfter: stopAfter, rolloutEvery: rolloutEvery}
	s.agent = newAgent(seed, &s.stats)
	return s
}

// play has the agent play the game until it ends or the turn is past stopAfter; a game that neither ends nor lets a player act is an error, in a clone as in the game.
func (s *simulation) play(g *engine.Game) error {
	if err := s.answerAll(g); err != nil {
		return err
	}
	for alive(g) > 1 && g.Turn() <= s.stopAfter {
		if s.agent.beginTurn(g) && s.rolloutEvery > 0 && g.Turn()%s.rolloutEvery == 0 {
			if err := s.rollout(g); err != nil {
				return err
			}
		}
		if !s.agent.act(g) {
			return fmt.Errorf("the game neither ended nor let a player act on turn %d", g.Turn())
		}
		s.stats.Acts++
		if err := s.answerAll(g); err != nil {
			return err
		}
	}
	return nil
}

// answerAll answers the choices the game waits for, as the default chooser would.
func (s *simulation) answerAll(g *engine.Game) error {
	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		chosen, _ := engine.DefaultChooser{}.Choose(g, c)
		if err := g.Answer(chosen); err != nil {
			return fmt.Errorf("answering a choice the game waits for with %v: %v", chosen, err)
		}
		s.stats.Answers++
	}
	return nil
}

// rollout plays a clone of the game to the end of the turn, as a simulator that looks ahead does, before the game goes on.
// The clone's agent starts as a copy of the game's, its source of randomness included, so the game goes on as it would have without the rollout.
func (s *simulation) rollout(g *engine.Game) error {
	ahead := newSimulation(0, g.Turn(), 0)
	ahead.agent.copyFrom(s.agent)
	if err := ahead.play(g.Clone()); err != nil {
		return fmt.Errorf("playing a clone: %v", err)
	}
	ahead.stats.CloneActs, ahead.stats.Acts, ahead.stats.Clones = ahead.stats.Acts, 0, 1
	s.stats.Add(ahead.stats)
	return nil
}

// alive returns the players who haven't lost.
func alive(g *engine.Game) (n int) {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			n++
		}
	}
	return n
}
