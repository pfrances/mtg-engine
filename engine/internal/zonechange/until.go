package zonechange

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// returning is what returning the objects exiled until an event asks.
type returning interface {
	ReturnAfter(model.ObjectID, objects.Until)
	OpponentBecameMonarchSince(p model.PlayerID, at cardtext.Timestamp) bool
	zonesMoving
	Exiled() []model.ObjectID
	Until(id model.ObjectID) objects.Until
}

// ReturnWhatLeftUntil returns each object exiled until an event, a source leaving the battlefield or an opponent becoming the monarch, that event having occurred,
// to the zone it was exiled from, under its owner's control (610.3, 610.3c), all at once (610.3d). Each returns at that event or never: one that can't,
// an Aura with nothing to enchant (303.4g), stays where it is. A source that has phased out hasn't left (702.26d).
func ReturnWhatLeftUntil(g returning) {
	var ms []objects.ZoneChange
	for _, id := range g.Exiled() {
		u := g.Until(id)
		left := u.Source != 0 && !g.Exists(u.Source)
		crowned := u.Since != 0 && g.OpponentBecameMonarchSince(u.Opponents, u.Since)
		if left || crowned {
			g.ReturnAfter(id, objects.Until{})
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: u.From, Controller: g.Owner(id)}})
		}
	}
	MoveAll(g, ms)
}
