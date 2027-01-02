package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/special"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// ExileFaceDown exiles the objects, then turns face down those that went to exile (406.3).
func (r *resolution) ExileFaceDown(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	r.g.world.Batch.Begin()
	defer r.g.world.End((*asks)(r.g))
	exiled := r.Exile(ids...)
	for _, left := range exiled {
		if left.To == model.ZoneExile {
			r.turn(left.Became, layers.ExiledFaceDown)
			r.g.knowledge.TurnedFaceDown(&r.g.world, (*asks)(r.g), left.Became, left.From)
		}
	}
	return exiled
}

// LetControllerLook has whoever controls the source look at the cards exiled face down, while it is on the battlefield (702.75a).
func (r *resolution) LetControllerLook(ids ...model.ObjectID) {
	if r.over {
		return
	}
	for _, id := range ids {
		r.g.knowledge.LetControllerLook(id, r.source)
	}
}

func (r *resolution) turn(id model.ObjectID, f layers.Facing) {
	r.g.world.Objects.SetFacing(id, f)
	r.g.world.Layers.Changed()
}

// Manifest has the player put the top card of their library onto the battlefield face down (701.40a). It is face down as it is put there,
// so that what reads it as it would exist reads the 2/2 creature (614.12, 708.3).
func (r *resolution) Manifest(p model.PlayerID) {
	r.each([]model.PlayerID{p}, func(p model.PlayerID) {
		for _, id := range r.g.world.Objects.TopOf(p, 1) {
			zonechange.Move(&r.g.world, (*asks)(r.g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p, Facing: layers.Manifested}})
		}
	})
}

// MayPlayWithoutPaying has you play the card, casting it (608.2g) or playing it as a land (305.1), if you choose to and can. A face-down card is turned face up
// just before, and turned down again if you don't play it (406.3a).
func (r *resolution) MayPlayWithoutPaying(id model.ObjectID) bool {
	if r.over || !r.g.world.Objects.Exists(id) || r.g.world.Objects.IsAbility(id) {
		return false
	}
	down := r.g.world.Objects.Object(id).Facing == layers.ExiledFaceDown
	if down {
		r.turn(id, layers.FaceUp)
	}
	if r.mayCast(id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()}) || special.PlayByInstruction(&r.g.world, (*asks)(r.g), r.you, id) {
		return true
	}
	if down {
		r.turn(id, layers.ExiledFaceDown)
	}
	return false
}
