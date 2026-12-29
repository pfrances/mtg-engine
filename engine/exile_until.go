package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (r *resolution) ExileUntilSourceLeaves(ids ...model.ObjectID) []model.LeftZone {
	if r.over || !r.g.objects.Exists(r.source) {
		return nil // 610.3a: the source has left already
	}
	return r.exileUntil(objects.Until{Source: r.source}, ids)
}

func (r *resolution) ExileUntilOpponentBecomesMonarch(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	put := r.g.objects.Object(r.object).Timestamp // when the spell or ability was put onto the stack
	if r.g.monarch.OpponentBecameSince(r.you, put) {
		return nil // 610.3a, 610.3b
	}
	// TODO(#543): a triggered ability's event counts from its triggering (610.3b), not from when it was put onto the stack.
	return r.exileUntil(objects.Until{Since: put, Opponents: r.you}, ids)
}

// exileUntil exiles the objects until the event, which has not occurred yet, each to return to the zone it was exiled from (610.3).
func (r *resolution) exileUntil(event objects.Until, ids []model.ObjectID) []model.LeftZone {
	r.g.batch.Begin() // what returns an object is set before the game settles
	defer r.g.batch.End((*batchPort)(r.g))
	moved := r.Exile(ids...)
	for _, left := range moved {
		event.From = left.From
		r.g.objects.ReturnAfter(left.Became, event) // read of the objects in exile alone
	}
	return moved
}
