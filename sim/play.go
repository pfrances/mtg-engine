package sim

import (
	"fmt"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// PlayOptions are how [Play] plays a game.
type PlayOptions struct {
	// Seed makes the agent's choices, apart from the game's own randomness ([engine.Config.Seed]): the same game played with the same seed is the same game each time.
	Seed uint64
	// StopAfter is the turn after which the game is left as it is, 1 or later: [Play] refuses a game without one, as a game need not come to an end.
	// A loop with an optional action in it isn't a draw (104.4b), and a player who skips their draws or puts cards back into their library needn't lose by drawing (704.5b).
	// A game left there isn't at fault: it may be a long one.
	StopAfter int
	// MostPermanents is how many permanents the game is played with: with more on the battlefield, it is left as it is, before the turn StopAfter says; 0 for no limit.
	// A board that grows without end, as of tokens that copy themselves on each land drop, makes every act slower than the last, so that the turns to stop after are never reached.
	// A game left there isn't at fault either.
	MostPermanents int
	// RolloutEvery has the game cloned as every turn that many begins, and the clone played to the end of the turn by a copy of the agent, as a simulator that looks ahead does; 0 for never.
	RolloutEvery int
}

// Play has the agent play every player of the game until it ends, the turn after StopAfter begins or more permanents than MostPermanents are on the battlefield, the choices the game waits for made as [engine.DefaultChooser] would,
// and adds to stats what the agent did, up to an error or a panic of the game too; a nil stats counts nothing. A game that neither ends nor lets a player act is an error, in a clone as in the game,
// and so is a StopAfter less than 1, before anything is played.
// The game is left at its first fault too ([engine.Game.Fault]), which Play returns wrapped, a clone's as the game's.
func Play(g *engine.Game, o PlayOptions, stats *Stats) error {
	if o.StopAfter < 1 {
		return fmt.Errorf("playing a game with StopAfter %d, want the turn to stop after, 1 or later", o.StopAfter)
	}
	s := newSimulation(o.Seed, o.StopAfter, o.RolloutEvery)
	s.mostPermanents = o.MostPermanents
	defer func() { // as the game panics too, what was done before is kept
		if stats != nil {
			stats.Add(s.stats)
		}
	}()
	return s.play(g)
}

// simulation plays a game by its agent, and counts what was done in stats.
type simulation struct {
	agent          *agent
	stopAfter      int // the turn after which the game is left as it is
	mostPermanents int // with more permanents on the battlefield, the game is left as it is; 0 for no limit
	rolloutEvery   int // the game is cloned as every turn that many begins, and the clone played to the end of the turn; 0 for never
	stats          Stats
}

// newSimulation returns a simulation whose agent's choices are those of the seed.
func newSimulation(seed uint64, stopAfter, rolloutEvery int) *simulation {
	s := &simulation{stopAfter: stopAfter, rolloutEvery: rolloutEvery}
	s.agent = newAgent(seed, &s.stats)
	return s
}

// play has the agent play the game until it ends, the turn is past stopAfter or the battlefield holds more than mostPermanents; a game that neither ends nor lets a player act is an error, in a clone as in the game.
// It replies to what the game waits on ([engine.Game.WaitsOn]), one wait at a time, while it waits ([engine.Game.Waits]) and has no fault; it returns the fault. The choices the act before led to are made before the game is left at a limit.
func (s *simulation) play(g *engine.Game) error {
	for g.Waits() && g.Fault() == nil {
		switch w := g.WaitsOn(); w.Kind {
		case engine.WaitKindChoice:
			if err := s.choose(g, w.Choice); err != nil {
				return err
			}
		case engine.WaitKindPriority, engine.WaitKindAttackers, engine.WaitKindBlockers:
			if g.Turn() > s.stopAfter || s.crowded(g) {
				return nil
			}
			if s.agent.beginTurn(g.Turn()) && s.rolloutEvery > 0 && g.Turn()%s.rolloutEvery == 0 {
				if err := s.rollout(g); err != nil {
					return err
				}
			}
			if !s.agent.act(g, w) {
				return stuck(g)
			}
			s.stats.Acts++
		}
	}
	if fault := g.Fault(); fault != nil {
		return fmt.Errorf("playing on turn %d: %w", g.Turn(), fault)
	}
	if !g.IsOver() {
		return stuck(g)
	}
	return nil
}

// stuck returns the error of a game that neither ended nor lets a player act.
func stuck(g *engine.Game) error {
	return fmt.Errorf("the game neither ended nor let a player act on turn %d", g.Turn())
}

// crowded reports whether the battlefield holds more permanents than the game is played with.
func (s *simulation) crowded(g *engine.Game) bool {
	if s.mostPermanents == 0 {
		return false
	}
	permanents := 0
	for p := range g.PlayerCount() {
		permanents += len(g.Permanents(model.PlayerID(p)))
	}
	return permanents > s.mostPermanents
}

// choose makes the choice the game waits for, as the default chooser would.
func (s *simulation) choose(g *engine.Game, c choices.Choice) error {
	chosen, _ := engine.DefaultChooser{}.Choose(g.ViewOf(c.Player), c)
	if err := g.Choose(c.Player, chosen); err != nil {
		return fmt.Errorf("choosing %v for player %d: %v", chosen, c.Player, err)
	}
	s.stats.Choices++
	return nil
}

// rollout plays a clone of the game to the end of the turn, as a simulator that looks ahead does, before the game goes on.
// The clone's agent starts as a copy of the game's, its source of randomness included, so the game goes on as it would have without the rollout.
func (s *simulation) rollout(g *engine.Game) error {
	ahead := newSimulation(0, g.Turn(), 0)
	ahead.mostPermanents = s.mostPermanents
	ahead.agent.copyFrom(s.agent)
	if err := ahead.play(g.Clone()); err != nil {
		return fmt.Errorf("playing a clone: %w", err)
	}
	ahead.stats.CloneActs, ahead.stats.Acts, ahead.stats.Clones = ahead.stats.Acts, 0, 1
	s.stats.Add(ahead.stats)
	return nil
}
