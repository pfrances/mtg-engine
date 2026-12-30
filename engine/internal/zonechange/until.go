package zonechange

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
)

// ReturnWhatLeftUntil returns each object exiled until an event, a source leaving the battlefield or an opponent becoming the monarch, that event having occurred,
// to the zone it was exiled from, under its owner's control (610.3, 610.3c), all at once (610.3d). Each returns at that event or never: one that can't,
// an Aura with nothing to enchant (303.4g), stays where it is. A source that has phased out hasn't left (702.26d).
func ReturnWhatLeftUntil(w *world.State, g Asks) {
	var ms []objects.ZoneChange
	for _, id := range w.Objects.Exiled() {
		u := w.Objects.Object(id).Until()
		left := u.Source != 0 && !w.Objects.Exists(u.Source)
		crowned := u.Since != 0 && g.OpponentBecameMonarchSince(u.Opponents, u.Since)
		if left || crowned {
			w.Objects.ReturnAfter(id, objects.Until{})
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: u.From, Controller: w.Owner(id)}})
		}
	}
	MoveAll(w, g, ms)
}
