package engine

// Settling is what the Comprehensive Rules make of a change to the game at once, which aren't state-based actions, as a batch of events closes:
// effects that end (611.2b), control that changed (302.6, 506.4) and what a player who left controls (800.4c).
// It asks the game for each thing that is another's, through the interfaces below.

// settlingChanges is what says whether there is something to settle.
type settlingChanges interface {
	Changes() int // how many changes there were to what the layers read ([layers.Layers.Changed])
}

// settlingEffects is how the effects that no longer hold, or apply to nothing, end as a batch closes (611.2b, 400.7).
type settlingEffects interface {
	BatchCloses()
}

// settlingControl is how the changes of control are noted, the permanents' own to tell (302.6).
type settlingControl interface {
	NoteControlChanges() []controlled // each permanent whose controller changed, with who controlled it before
}

// settlingRemoval is how a permanent that changed controllers leaves combat (506.4).
type settlingRemoval interface {
	RemoveFromCombat(id ObjectID)
}

// settlingStopped is how what stopped being a creature or a planeswalker leaves combat (506.4).
type settlingStopped interface {
	RemoveWhatStoppedBeing()
}

// settlingLeaving is how what a player who left would be left controlling is exiled (800.4c).
type settlingLeaving interface {
	ExileWhatLeftPlayersControl(changed []controlled) // changed are the permanents whose controller changed, with who controlled each before
}

// controlSettling is what settling asks in all.
type controlSettling interface {
	settlingChanges
	settlingEffects
	settlingControl
	settlingRemoval
	settlingLeaving
	settlingStopped
}

// settlingWriter is what settling writes its state in, for the game's fingerprint.
type settlingWriter interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Flag(v bool)
}

// settling is when the game last settled.
type settling struct {
	// settledAt is how many changes there had been to what the layers read ([layers.Layers.Changes]) as the game last settled ([settling.settle]). While there have been more,
	// something is left to settle, which the batch that closes next does, whether or not it has an event. Between acts nothing is: the act that made a change closed a batch.
	settledAt int
}

// fingerprintUnsettled writes whether something is left to settle.
func (s *settling) fingerprintUnsettled(w settlingWriter, changes int) {
	w.Flag(s.isUnsettled(changes))
}

// isUnsettled reports whether something the layers read changed since the game last settled, given how many changes there have been ([layers.Layers.Changes]).
func (s *settling) isUnsettled(changes int) bool { return changes != s.settledAt }

// settle applies the consequences the Comprehensive Rules make of a change to the game at once, which aren't state-based actions, as a batch of events closes:
//   - the effects whose condition no longer holds end (611.2b), and those with nothing left to apply to are dropped (400.7), as are the designations of objects that have ceased to exist;
//   - what changed controllers is noted ([permanents.noteControlChanges], 302.6) and leaves combat (506.4);
//   - what stopped being a creature or a planeswalker leaves combat (506.4);
//   - what a player who left the game is left controlling is exiled ([leaving.exileWhatLeftPlayersControl]): 800.4c.
//
// It is called by [eventBatch.close] alone, which calls it again while it ended an effect, which changes the layers again: another effect's condition may depend on that effect,
// and each pass that ends an effect needs one effect to end, which are finite, so it ends.
// TODO(#192): a condition is read at every batch close, between the instructions of the resolution that created the effect too, where 611.2b reads it at the end of that resolution.
func (s *settling) settle(g controlSettling) {
	s.settledAt = g.Changes() // before anything here makes a change, which is settled in its turn
	g.BatchCloses()
	changed := g.NoteControlChanges()
	for _, c := range changed {
		g.RemoveFromCombat(c.id) // 506.4
	}
	g.ExileWhatLeftPlayersControl(changed)
	g.RemoveWhatStoppedBeing()
}
