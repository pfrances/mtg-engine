// Package phasing has permanents phase out and phase in (702.26), which is no change of zone (702.26d).
// It keeps nothing: what a phased-out permanent keeps of how it phased out is its object's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package phasing

import (
	"slices"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// phasedReading is what telling whether a permanent is phased out asks (702.26b).
type phasedReading interface {
	Exists(id model.ObjectID) bool
	Zone(id model.ObjectID) model.Zone
}

// layersChanging is what a change to what the layers read is made within, as one event.
type layersChanging interface {
	BeginSimultaneous()
	LayersChanged()
	EndSimultaneous()
}

// phasingWith is what finding what phases out, and under whose control, asks (702.26g).
type phasingWith interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	Battlefield() []model.ObjectID      // in the order the permanents entered it
	AttachedTo(id model.ObjectID) model.ObjectID
	Controller(id model.ObjectID) model.PlayerID
}

// phasingOut is what phasing permanents out asks (702.26b).
type phasingOut interface {
	layersChanging
	phasingWith
	PhaseOut(id model.ObjectID)
	SetPhased(id model.ObjectID, s objects.PhasedOutStatus)
	RemoveFromCombat(id model.ObjectID) // 506.4
}

// phasedOut is what reading the phased-out permanents asks.
type phasedOut interface {
	PhasedOut() []model.ObjectID
	PhasedStatus(id model.ObjectID) objects.PhasedOutStatus
}

// hostLosing is what having a permanent that phased in unattached asks (702.26i).
type hostLosing interface {
	AttachedTo(id model.ObjectID) model.ObjectID
	Exists(id model.ObjectID) bool
	Unattach(id model.ObjectID)
}

// phasingIn is what phasing permanents in asks (702.26c).
type phasingIn interface {
	layersChanging
	phasedOut
	hostLosing
	PhaseIn(id model.ObjectID)
	SetPhased(id model.ObjectID, s objects.PhasedOutStatus)
}

// IsPhasedOut reports whether the permanent is phased out (702.26b); false for an object that isn't on the battlefield and for an ID no object has had,
// and for a phased-out permanent that has ceased to exist.
func IsPhasedOut(g phasedReading, id model.ObjectID) bool {
	return g.Exists(id) && g.Zone(id) == objects.ZonePhasedOut
}

// PhaseOut has the permanents phase out (702.26b), all at once, under the control of the player who controls each, and with them, indirectly, what is attached to them,
// and to what is (702.26g), one that phases out both ways phasing out indirectly (702.26h). Each is removed from combat (506.4). An object that isn't a permanent is left out.
func PhaseOut(g phasingOut, ids []model.ObjectID) {
	var out []model.ObjectID
	for _, id := range ids {
		if g.IsPermanent(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return
	}
	for i := 0; i < len(out); i++ {
		for _, a := range g.Battlefield() {
			if g.AttachedTo(a) == out[i] && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	under := make([]model.PlayerID, len(out)) // read before any phases out, as the controller of each is read from the layers of the battlefield
	for i, id := range out {
		under[i] = g.Controller(id)
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // deferred calls rather than a closure, which would escape through the port
	for _, id := range out {
		g.PhaseOut(id) // one at a time, so that the list stays in its frame rather than escape through the port
	}
	for i, id := range out {
		g.SetPhased(id, objects.PhasedOutStatus{Under: under[i], InUntapStepOf: under[i], Indirectly: slices.Contains(out, g.AttachedTo(id))})
		g.RemoveFromCombat(id)
	}
}

// phaseIn has the phased-out permanents phase in (702.26c), all at once, and with them those that phased out indirectly with them (702.26g), still attached.
// Each takes its place again among the permanents in the order they entered the battlefield, which phasing isn't (702.26d). One that phased out directly while attached
// to an object that has since left the battlefield phases in unattached (702.26i), without triggering what triggers on a permanent becoming unattached (702.26j).
func phaseIn(g phasingIn, ids []model.ObjectID) {
	in := slices.Clone(ids)
	for i := 0; i < len(in); i++ {
		for _, a := range g.PhasedOut() {
			if g.PhasedStatus(a).Indirectly && g.AttachedTo(a) == in[i] {
				in = append(in, a)
			}
		}
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	for _, id := range in {
		g.PhaseIn(id) // one at a time, as PhaseOut moves them
	}
	for _, id := range in {
		g.SetPhased(id, objects.PhasedOutStatus{})
	}
	for _, id := range in {
		if host := g.AttachedTo(id); host != 0 && !g.Exists(host) {
			g.Unattach(id)
		}
	}
}

// PhaseInUnder has the permanents that phase in during player p's untap step, as it begins (502.1), phase in: those that phased out directly under their control, or that a player
// who left the game passed on to them (702.26n), with what phased out indirectly with them.
// The permanents with phasing p controls are not made to phase out at the same time (702.26a): no card of the catalog has phasing.
func PhaseInUnder(g phasingIn, p model.PlayerID) {
	var in []model.ObjectID
	for _, id := range g.PhasedOut() {
		if s := g.PhasedStatus(id); s.InUntapStepOf == p && !s.Indirectly {
			in = append(in, id)
		}
	}
	if len(in) > 0 {
		phaseIn(g, in)
	}
}
