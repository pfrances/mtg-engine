package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (r *resolution) ExileUntilSourceLeaves(ids ...model.ObjectID) []model.LeftZone {
	if r.over || !r.g.world.Objects.Exists(r.source) {
		return nil // 610.3a: the source has left already
	}
	return r.exileUntil(objects.Until{Source: r.source}, ids)
}

func (r *resolution) ExileUntilOpponentBecomesMonarch(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	since := r.g.world.Objects.Object(r.object).EventsSince()
	if r.g.monarch.OpponentBecameSince(r.you, since) {
		return nil // 610.3a, 610.3b
	}
	return r.exileUntil(objects.Until{Since: since, Opponents: r.you}, ids)
}

// exileUntil exiles the objects until the event, which has not occurred yet, each to return to the zone it was exiled from (610.3).
func (r *resolution) exileUntil(event objects.Until, ids []model.ObjectID) []model.LeftZone {
	r.g.world.Batch.Begin() // what returns an object is set before the game settles
	defer r.g.world.End((*asks)(r.g))
	moved := r.Exile(ids...)
	for _, left := range moved {
		event.From = left.From
		r.g.world.Objects.ReturnAfter(left.Became, event) // read of the objects in exile alone
	}
	return moved
}
