package engine

import "mtg-engine/model"

func (r *resolution) Explore(id model.ObjectID) {
	if r.over {
		return
	}
	permanent, ok := r.g.Object(id) // as it last existed, if it has left the battlefield (701.44c)
	if !ok {
		return
	}
	p := permanent.Controller
	top := r.g.world.Objects.TopOf(p, 1)
	r.Reveal(top...)
	if len(top) == 1 && r.Object(top[0]).Types.Has(model.CardTypeLand) {
		r.PutIntoHand(top...)
		return
	}
	r.putCounters(putBy(p), model.CounterKindPlusOnePlusOne, 1, id)
	if chosen, ok := r.MayChoose(p, model.Purpose{Action: model.ActionExplore}, top); ok {
		r.PutIntoGraveyard(chosen)
	}
}
