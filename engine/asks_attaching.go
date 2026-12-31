package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (g *asks) AttachingAsItEnters(m objects.ZoneChange) (attachTo model.ObjectID, left model.LeftZone, enters bool) {
	left, enters = attaching.AsItEnters((*attachingPort)(g), &m)
	return m.AttachTo, left, enters
}

func (g *asks) Bestowed(id model.ObjectID) bool {
	return attaching.Bestowed((*attachingPort)(g), id)
}

func (g *asks) EnterAttached(id, to model.ObjectID) {
	attaching.EnterAttached((*attachingPort)(g), id, to)
}

func (g *asks) UnattachFrom(hosts []model.ObjectID) {
	attaching.UnattachFrom((*attachingPort)(g), hosts)
}
