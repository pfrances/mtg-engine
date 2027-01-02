package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (g *asks) AttachingAsItEnters(m objects.ZoneChange) (attachTo model.Recipient, left model.LeftZone, enters bool) {
	left, enters = attaching.AsItEnters(&g.world, g, &m)
	return m.AttachTo, left, enters
}

func (g *asks) Bestowed(id model.ObjectID) bool {
	return attaching.Bestowed(&g.world, id)
}

func (g *asks) EnterAttached(id model.ObjectID, to model.Recipient) {
	attaching.EnterAttached(&g.world, g, id, to)
}

func (g *asks) Unattach(id model.ObjectID) {
	attaching.Unattach(&g.world, g, id)
}

func (g *asks) UnattachFrom(hosts []model.ObjectID) {
	attaching.UnattachFrom(&g.world, g, hosts)
}

func (g *asks) IllegalAttachments() (graveyard, unattached []model.ObjectID) {
	return attaching.IllegalAttachments(&g.world, g)
}
