package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/model"
)

// ExileFaceDown exiles the objects, then turns face down those that went to exile (406.3).
func (r *resolution) ExileFaceDown(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	r.g.batch.Begin()
	defer r.g.batch.End((*batchPort)(r.g))
	exiled := r.Exile(ids...)
	for _, left := range exiled {
		if left.To == model.ZoneExile {
			r.turnFaceDown(left.Became, true)
		}
	}
	return exiled
}

func (r *resolution) turnFaceDown(id model.ObjectID, down bool) {
	r.g.objects.SetFaceDown(id, down)
	r.g.layers.Changed()
}

// MayPlayWithoutPaying has you play the card, casting it (608.2g) or playing it as a land (305.1), if you choose to and can. A face-down card is turned face up
// just before, and turned down again if you don't play it (406.3a).
func (r *resolution) MayPlayWithoutPaying(id model.ObjectID) bool {
	if r.over || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return false
	}
	down := r.g.objects.Object(id).FaceDown
	if down {
		r.turnFaceDown(id, false)
	}
	if r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()}) || activating.PlayByInstruction((*activatingPort)(r.g), r.you, id) {
		return true
	}
	if down {
		r.turnFaceDown(id, true)
	}
	return false
}
