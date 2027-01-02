package engine

import (
	"slices"

	"mtg-engine/model"
)

// Observed is something that happened in a game, as its observer is told it.
type Observed struct {
	Turn int // the turn it happened in ([Game.Turn])
	// Batch tells what happened at once (603.2c, 704.3): within one telling, events of the same batch happened at once, and batches are numbered in the order they are told.
	// A player's loss is a batch of its own, numbered before the other events of the state-based check that made it, which happen at once with it (603.10f, 704.3).
	Batch int
	Event model.Event
}

// Observer is told what happens in a game, see [Config.Observer] and docs/adr/0003-events-told-per-act.md.
type Observer interface {
	// Observe is told what happened in the act just done, in order. It reads the game: an act from inside it returns [ErrActUnderWay], or [ErrGameOver] once the game is over (104.1). It is not told of an act that was refused, nor of one the game waits for a choice in, until it is made.
	// The objects the events name are read through g, as they are once the act is done, or as they last were (608.2h).
	// happened is the game's memory, which holds until Observe returns, and nothing of an event is to be modified.
	Observe(g *Game, happened []Observed)
}

// observation is what the driver keeps of the game's events, to tell the observer once the act is done.
type observation struct {
	observer Observer // nil if nothing is kept
	held     []Observed
	batches  int // how many batches were noted in the act being done
}

// begin forgets what is held, as an act begins.
func (o *observation) begin() { o.held, o.batches = o.held[:0], 0 }

// note holds the events that happened at once in the turn.
func (o *observation) note(turn int, events []model.Event) {
	if o.observer == nil {
		return
	}
	o.batches++
	for _, e := range events {
		o.held = append(o.held, Observed{Turn: turn, Batch: o.batches, Event: e})
	}
}

// forget drops the events held from the one at from until the one at to, of an action the game reverses, which never happened (734.1).
func (o *observation) forget(from, to int) { o.held = slices.Delete(o.held, from, to) }

// tell tells the observer what happened in the act just done, unless the game waits for a choice in it, or nothing did.
func (o *observation) tell(g *Game) {
	if g.waiting != nil || len(o.held) == 0 {
		return
	}
	g.driver.acting = true // an act from inside Observe is refused
	defer func() { g.driver.acting = false }()
	o.observer.Observe(g, slices.Clip(o.held))
}
