package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (r *resolution) ExileUntilSourceLeaves(ids ...model.ObjectID) []model.LeftZone {
	if r.over || !r.g.objects.Exists(r.source) {
		return nil // 610.3a: the source has left already
	}
	r.g.batch.Begin() // what returns an object is set before the game settles
	defer r.g.batch.End((*batchPort)(r.g))
	moved := r.Exile(ids...)
	for _, left := range moved {
		r.g.objects.ReturnAfter(left.Became, objects.UntilLeaves{Source: r.source, From: left.From}) // read of the objects in exile alone
	}
	return moved
}
