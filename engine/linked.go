package engine

import "mtg-engine/model"

func (r *resolution) Link(ids ...model.ObjectID) {
	if r.over {
		return
	}
	for _, id := range ids {
		if r.g.world.Objects.Exists(id) {
			r.g.world.Objects.Link(id, r.source)
		}
	}
}

func (r *resolution) Linked() []model.ObjectID {
	if r.over {
		return nil
	}
	return r.g.world.Objects.LinkedTo(r.source)
}
