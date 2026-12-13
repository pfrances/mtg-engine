package engine

import "mtg-engine/model"

// record adds the event to the batch of events happening now.
// The batch is the event alone, and closes at once, unless it is recorded between [Game.beginSimultaneous] and [Game.endSimultaneous].
// An action that changes the game and then records brackets both, so that the batch closes once the game has changed, and the game settles ([Game.settle]) as it does:
// a mutator that records nothing is a batch of its own, which the same bracket makes, unless it is called inside an action's, which it then joins.
func (g *Game) record(e model.Event) {
	g.beginSimultaneous()
	g.events = append(g.events, e)
	g.endSimultaneous()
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

// collectTriggered has the triggered abilities the events trigger wait to be put on the stack (603.3).
func (g *Game) collectTriggered(events []model.Event) {
	g.pending = append(g.pending, g.triggered(events)...)
}

// closeBatch closes the batch of events that just happened: it checks them for the triggered abilities they trigger (603.2), which wait to be put on the stack, then forgets them;
// what was attached to a permanent that left then becomes unattached ([Game.unattachFromLeft]); then the game settles ([Game.settle]), which may make another batch of events:
// the batch is closed again until no event is left to check and nothing is left to settle. It closes when the outermost bracket ends: the bracket of an action,
// or of a mutator of what the layers read, which has no event to record ([Game.changingLayers]).
// Checking first, before anything else happens, fixes each ability's controller (603.3a) and the game state its trigger condition reads (603.10),
// and the battlefield immediately before a leaves-the-battlefield event is what an ability that looks back sees (603.10a): an effect that lapses because of the event
// (611.2b) comes after it, so a look-back sees the controllers as they were. The cost is that an ability that doesn't look back and triggers in the batch of a lapse sees
// the controllers from before it, where 603.2 reads them after. TODO(#155): no catalog card reaches it.
// The battlefield as the batch's replacement effects read it ([Game.beforeEvent]) is the batch's own: a later event reads the battlefield as it is then (614.4).
// What it does belongs to the batch, so brackets opened inside it join it: it ends by the loop alone.
//
// It does nothing while an act is unwound ([driver.stop]): what was in progress is never gone on with, and a close could ask a choice nobody waits for.
func (g *Game) closeBatch() {
	if g.driver.stopping {
		return
	}
	g.simultaneousDepth++
	for len(g.events) > 0 || len(g.leftHosts) > 0 || g.unsettled {
		g.before = nil
		events := g.events
		g.events = nil // a batch of its own for what triggered, which keeps the events
		g.collectTriggered(events)
		if len(g.leftHosts) > 0 {
			g.unattachFromLeft()
		}
		g.settle()
	}
	g.before = nil // a batch that recorded no event read its replacements too
	g.simultaneousDepth--
}
