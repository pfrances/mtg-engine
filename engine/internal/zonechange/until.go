package zonechange

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// returning is what returning the objects exiled until their source left asks.
type returning interface {
	ReturnAfter(model.ObjectID, objects.UntilLeaves)
	zonesMoving
	Exiled() []model.ObjectID
	Until(id model.ObjectID) objects.UntilLeaves
}

// ReturnWhatLeftUntil returns each object exiled until a source left the battlefield, that source having left, to the zone it was exiled from, under its owner's control
// (610.3, 610.3c), all at once (610.3d). Each returns at that event or never: one that can't, an Aura with nothing to enchant (303.4g), stays
// where it is. A source that has phased out hasn't left (702.26d).
func ReturnWhatLeftUntil(g returning) {
	var ms []objects.ZoneChange
	for _, id := range g.Exiled() {
		if u := g.Until(id); u.Source != 0 && !g.Exists(u.Source) {
			g.ReturnAfter(id, objects.UntilLeaves{})
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: u.From, Controller: g.Owner(id)}})
		}
	}
	MoveAll(g, ms)
}
