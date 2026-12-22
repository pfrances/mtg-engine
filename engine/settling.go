package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
)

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

// settlingControl is what settling asks the layers of control (613.1b).
type settlingControl interface {
	ControlChanged() bool // whether an effect changes the control of anything
	RecomputeControl(what string)
	BattlefieldLayers() []layers.Row // read only
	GivenWhilePhasedOut(id ObjectID) (PlayerID, bool)
}

// settlingControllers is what settling asks the layers of who controls one object.
type settlingControllers interface {
	Controller(id ObjectID) PlayerID
	PhasedOutController(id ObjectID) PlayerID
}

// settlingZones is where the objects settling looks at are.
type settlingZones interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	IsPhasedOut(id ObjectID) bool
}

// settlingObjects is what settling asks of the objects, and notes on a permanent that changes controllers.
type settlingObjects interface {
	settlingZones
	RawController(id ObjectID) PlayerID // the one it entered under, which no effect has changed
	SetEnteredTurn(id ObjectID, turn int)
}

// settlingSeats is which players have left the game (800.4).
type settlingSeats interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	HasLeft(p PlayerID) bool
}

// settlingTurn is the turn that control changes in (302.6).
type settlingTurn interface {
	Number() int
}

// settlingRemoval is how a permanent that changed controllers leaves combat (506.4).
type settlingRemoval interface {
	RemoveFromCombat(id ObjectID)
}

// settlingStopped is how what stopped being a creature or a planeswalker leaves combat (506.4).
type settlingStopped interface {
	RemoveWhatStoppedBeing()
}

// settlingChecks is what settling asks of the game's checks.
type settlingChecks interface {
	RecomputesControlChanges() bool // whether this read of the fast path is one [Checks.RecomputeEvery] samples
}

// settlingExiles is how what a player who left controls is exiled (800.4c).
type settlingExiles interface {
	KnowTogether(ids []ObjectID) // 608.2h
	Exile(id ObjectID)
	ExilePhasedOut(id ObjectID)
}

// settlingLeaving is how what a player who left would be left controlling is exiled (800.4c).
type settlingLeaving interface {
	ExileWhatLeftPlayersControl(was []controlled) // was are the permanents effects gave as the game last settled, with who controlled each
}

// settlingNoting is what noting the changes of control asks.
type settlingNoting interface {
	settlingControl
	settlingObjects
	settlingTurn
	settlingRemoval
	settlingChecks
}

// settlingExiling is what exiling what left players control asks.
type settlingExiling interface {
	settlingZones
	settlingSeats
	settlingControllers
	settlingExiles
}

// controlSettling is what settling asks in all.
type controlSettling interface {
	settlingChanges
	settlingEffects
	settlingNoting
	settlingLeaving
	settlingStopped
}

// settlingWriter is what settling writes its state in, for the game's fingerprint.
type settlingWriter interface {
	Num(n int)
	Flag(v bool)
	Line(part string)
}

// controlled is a permanent on the battlefield with the player who controlled it.
type controlled struct {
	id ObjectID
	by PlayerID
}

// settling is when the game last settled and what it was last settled with.
type settling struct {
	// settledAt is how many changes there had been to what the layers read ([layers.Layers.Changes]) as the game last settled ([settling.settle]). While there have been more,
	// something is left to settle, which the batch that closes next does, whether or not it has an event. Between acts nothing is: the act that made a change closed a batch.
	settledAt int
	// controlledByEffects are the permanents that an effect of layer 2 gave, as the game last settled, to a player other than the one they entered the battlefield under,
	// with that player: what [settling.noteControlChanges] compares the layers' next table with. A permanent that phased out keeps its entry while it is phased out (702.26d).
	controlledByEffects []controlled
}

// copyInto returns a copy of the settling that shares with it no memory changed in place, made in what into holds where it is large enough.
func (s *settling) copyInto(into settling) settling {
	c := *s
	c.controlledByEffects = refill(into.controlledByEffects, s.controlledByEffects)
	return c
}

// fingerprintUnsettled writes whether something is left to settle. Settling is written in two places of the fingerprint: this and the control it noted.
func (s *settling) fingerprintUnsettled(w settlingWriter, changes int) {
	w.Flag(s.isUnsettled(changes))
}

// fingerprintControl writes the control settling noted.
func (s *settling) fingerprintControl(w settlingWriter) {
	w.Line("controlledByEffects")
	for _, c := range s.controlledByEffects {
		w.Num(int(c.id))
		w.Num(int(c.by))
	}
}

// isUnsettled reports whether something the layers read changed since the game last settled, given how many changes there have been ([layers.Layers.Changes]).
func (s *settling) isUnsettled(changes int) bool { return changes != s.settledAt }

// settle applies the consequences the Comprehensive Rules make of a change to the game at once, which aren't state-based actions, as a batch of events closes:
//   - the effects whose condition no longer holds end (611.2b), and those with nothing left to apply to are dropped (400.7), as are the designations of objects that have ceased to exist;
//   - what changed controllers is noted ([settling.noteControlChanges]): 302.6 and 506.4;
//   - what stopped being a creature or a planeswalker leaves combat (506.4);
//   - what a player who left the game is left controlling is exiled ([leaving.exileWhatLeftPlayersControl]): 800.4c.
//
// It is called by [eventBatch.close] alone, which calls it again while it ended an effect, which changes the layers again: another effect's condition may depend on that effect,
// and each pass that ends an effect needs one effect to end, which are finite, so it ends.
// TODO(#192): a condition is read at every batch close, between the instructions of the resolution that created the effect too, where 611.2b reads it at the end of that resolution.
func (s *settling) settle(g controlSettling) {
	s.settledAt = g.Changes() // before anything here makes a change, which is settled in its turn
	g.BatchCloses()
	was := s.controlledByEffects
	s.noteControlChanges(g)
	g.ExileWhatLeftPlayersControl(was)
	g.RemoveWhatStoppedBeing()
}

// noteControlChanges notes each permanent that came under the control of a player other than the one who controlled it as the game last settled:
//   - it has come under its new controller's control this turn, so they haven't controlled it continuously since their most recent turn began (302.6);
//   - it leaves combat (506.4).
//
// What it compares with is [settling.controlledByEffects]; the controller a permanent entered under, which no effect has changed and only its leaving the battlefield does,
// is the raw one. It does nothing while no effect changes a controller, and none did.
func (s *settling) noteControlChanges(g settlingNoting) {
	control := g.ControlChanged()
	if !control && len(s.controlledByEffects) == 0 {
		if g.RecomputesControlChanges() {
			g.RecomputeControl("the control changes not looked for")
		}
		return
	}
	var now []controlled // a slice of its own: the list stored is still read, below, once this one is built
	if control {
		for _, r := range g.BattlefieldLayers() {
			if r.State.Controller != g.RawController(r.ID) {
				now = append(now, controlled{r.ID, r.State.Controller})
			}
		}
	}
	// by returns who controlled the permanent as of the list, who raw says if it isn't one.
	by := func(list []controlled, id ObjectID) PlayerID {
		if i := slices.IndexFunc(list, func(c controlled) bool { return c.id == id }); i >= 0 {
			return list[i].by
		}
		return g.RawController(id)
	}
	for _, c := range s.controlledByEffects {
		if g.IsPhasedOut(c.id) {
			if by, ok := g.GivenWhilePhasedOut(c.id); ok {
				now = append(now, controlled{c.id, by}) // 702.26d: phasing in under the effect that gives it is no change of control
			}
		}
	}
	for _, c := range slices.Concat(s.controlledByEffects, now) {
		if !g.IsPermanent(c.id) {
			continue
		}
		if was, is := by(s.controlledByEffects, c.id), by(now, c.id); was != is {
			g.SetEnteredTurn(c.id, g.Number()) // 302.6
			g.RemoveFromCombat(c.id)           // 506.4
		}
	}
	s.controlledByEffects = now
}

// exileWhatLeftPlayersControl exiles each permanent of those an effect gave a player, as the game last settled (was, the list before [settling.noteControlChanges] replaced it),
// that a player who has left the game controls now (800.4c): the effect that gave it ended, none other gives it to a player in the game, and the player it entered the battlefield under has left.
// 800.4a ended the effects the player controlled the permanents with, and removed the objects they owned, but a permanent they didn't own that another player controlled stays
// with that player until their effect ends. A phased-out one it ends for is exiled too if it would phase in under that player (702.26n). They are exiled together, once each is found.
func (*settling) exileWhatLeftPlayersControl(g settlingExiling, was []controlled) {
	var exiled, phasedOut []ObjectID
	for _, c := range was {
		switch {
		case g.IsPermanent(c.id) && g.HasLeft(g.Controller(c.id)):
			exiled = append(exiled, c.id)
		case g.IsPhasedOut(c.id) && g.HasLeft(g.PhasedOutController(c.id)): // it would phase in under the player who left (702.26n)
			phasedOut = append(phasedOut, c.id)
		}
	}
	g.KnowTogether(slices.Concat(exiled, phasedOut)) // 608.2h
	for _, id := range exiled {
		g.Exile(id) // 800.4c
	}
	for _, id := range phasedOut {
		g.ExilePhasedOut(id) // 800.4c
	}
}
