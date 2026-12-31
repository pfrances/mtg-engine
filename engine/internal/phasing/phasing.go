// Package phasing has permanents phase out and phase in (702.26), which is no change of zone (702.26d).
// It keeps nothing: what a phased-out permanent keeps of how it phased out is its object's.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package phasing

import (
	"slices"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what phasing asks of the others: the batch its changes close, the removal from combat, and the unattaching of what phased in.
type Asks interface {
	eventbatch.Closing
	RemoveFromCombat(id model.ObjectID) // 506.4
	Unattach(id model.ObjectID)
}

// PhaseOut has the permanents phase out (702.26b), all at once, under the control of the player who controls each, and with them, indirectly, what is attached to them,
// and to what is (702.26g), one that phases out both ways phasing out indirectly (702.26h). Each is removed from combat (506.4). An object that isn't a permanent is left out.
func PhaseOut(w *world.State, g Asks, ids []model.ObjectID) {
	var out []model.ObjectID
	for _, id := range ids {
		if w.Objects.Permanent(id) != nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return
	}
	for i := 0; i < len(out); i++ {
		for _, a := range w.Battlefield() {
			if w.Objects.Object(a).AttachedTo == out[i] && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	under := make([]model.PlayerID, len(out)) // read before any phases out, as the controller of each is read from the layers of the battlefield
	for i, id := range out {
		under[i] = w.Controller(id)
	}
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.PhaseOut(out)
	for i, id := range out {
		w.Objects.SetPhased(id, objects.PhasedOutStatus{Under: under[i], InUntapStepOf: under[i], Indirectly: slices.Contains(out, w.Objects.Object(id).AttachedTo)})
		g.RemoveFromCombat(id)
	}
}

// phaseIn has the phased-out permanents phase in (702.26c), all at once, and with them those that phased out indirectly with them (702.26g), still attached.
// Each takes its place again among the permanents in the order they entered the battlefield, which phasing isn't (702.26d). One that phased out directly while attached
// to an object that has since left the battlefield phases in unattached (702.26i), without triggering what triggers on a permanent becoming unattached (702.26j).
func phaseIn(w *world.State, g Asks, ids []model.ObjectID) {
	in := slices.Clone(ids)
	for i := 0; i < len(in); i++ {
		for _, a := range w.PhasedOut() {
			if w.Objects.Object(a).Phased().Indirectly && w.Objects.Object(a).AttachedTo == in[i] {
				in = append(in, a)
			}
		}
	}
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.PhaseIn(in)
	for _, id := range in {
		w.Objects.SetPhased(id, objects.PhasedOutStatus{})
	}
	for _, id := range in {
		if host := w.Objects.Object(id).AttachedTo; host != 0 && !w.Objects.Exists(host) {
			g.Unattach(id)
		}
	}
}

// PhaseInUnder has the permanents that phase in during player p's untap step, as it begins (502.1), phase in: those that phased out directly under their control, or that a player
// who left the game passed on to them (702.26n), with what phased out indirectly with them.
// The permanents with phasing p controls are not made to phase out at the same time (702.26a): no card of the catalog has phasing.
func PhaseInUnder(w *world.State, g Asks, p model.PlayerID) {
	var in []model.ObjectID
	for _, id := range w.PhasedOut() {
		if s := w.Objects.Object(id).Phased(); s.InUntapStepOf == p && !s.Indirectly {
			in = append(in, id)
		}
	}
	if len(in) > 0 {
		phaseIn(w, g, in)
	}
}
