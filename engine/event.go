package engine

import "mtg-engine/model"

// record adds the event to the batch of events happening now.
// The batch is the event alone, and closes at once, unless it is recorded between [Game.beginSimultaneous] and [Game.endSimultaneous].
func (g *Game) record(e model.Event) {
	g.events = append(g.events, e)
	if g.simultaneousDepth == 0 {
		g.closeBatch()
	}
}

// beginSimultaneous starts a single event (704.3): every event recorded until the matching [Game.endSimultaneous] is part of one batch,
// so that each triggered ability looking back in time sees them all (603.10a).
// Simultaneous actions begun inside other simultaneous actions are part of the same event.
func (g *Game) beginSimultaneous() { g.simultaneousDepth++ }

// endSimultaneous ends the single event the matching [Game.beginSimultaneous] started; the batch closes once the outermost one ends.
func (g *Game) endSimultaneous() {
	g.simultaneousDepth--
	if g.simultaneousDepth == 0 {
		g.closeBatch()
	}
}

// closeBatch checks the batch of events that just happened for the triggered abilities they trigger (603.2), which wait to be put on the stack, then forgets the events;
// what was attached to a permanent that left then becomes unattached ([Game.unattachFromLeft]).
// Checking as the batch closes, before anything else happens, fixes each ability's controller (603.3a) and the game state its trigger condition reads (603.10).
// The battlefield as the batch's replacement effects read it ([Game.beforeEvent]) is the batch's own: a later event reads the battlefield as it is then (614.4).
func (g *Game) closeBatch() {
	g.before = nil
	events := g.events
	g.events = nil // a batch of its own for what triggered, which keeps the events
	triggered := g.triggered(events)
	g.pending = append(g.pending, triggered...)
	if len(g.leftHosts) > 0 {
		g.unattachFromLeft()
	}
}
