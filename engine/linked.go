package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

func (r *resolution) Link(ids ...model.ObjectID) {
	if r.over {
		return
	}
	for _, id := range ids {
		if r.g.world.Objects.Exists(id) {
			r.g.world.Objects.Link(id, r.source)
			r.g.world.Layers.ChangedIfRead(layers.LinkedCards) // a static ability may read them
		}
	}
}

func (v *view) Linked() []model.ObjectID {
	if v.over {
		return nil
	}
	v.depends(layers.LinkedCards)
	return v.g.world.Objects.LinkedTo(v.source)
}
