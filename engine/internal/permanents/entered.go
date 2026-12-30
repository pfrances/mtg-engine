package permanents

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// turnEntries are the permanents that entered the battlefield this turn, in the order they did, each as it was as it entered, its controller the player
// under whose control it did: what a card looking back reads, wherever they are and whatever they are now (608.2i).
type turnEntries []entry

// entry is one of them.
type entry struct {
	as model.Object // what the permanent was as it entered
}

// NoteEntered notes the permanents the events had enter the battlefield, as their batch closes, so that what each entered with is on it.
// Phasing in isn't entering (702.26d), and records no such event.
func (pm *Permanents) NoteEntered(w *world.State, events []model.Event) {
	var now turnEntries // all of them are taken before the layers are told of any
	for _, e := range events {
		if entered, ok := e.(model.EnteredZone); ok && entered.To == model.ZoneBattlefield {
			now = append(now, entry{as: w.Object(entered.Object)})
		}
	}
	if len(now) > 0 {
		pm.entries = append(pm.entries, now...)
		w.Layers.ChangedIfRead(layers.PermanentsEntered)
	}
}

// Entered returns how many of the permanents that entered this turn match, each as it entered.
func (pm *Permanents) Entered(v model.View, f model.ObjectFilter) int {
	n := 0
	for _, e := range pm.entries {
		if f.Matches(v, e.as) {
			n++
		}
	}
	return n
}

// ForgetTurnPermanents forgets the permanents that entered and left the battlefield, as a turn begins.
func (pm *Permanents) ForgetTurnPermanents() {
	pm.entries = pm.entries[:0]
	pm.departures = pm.departures[:0]
}
