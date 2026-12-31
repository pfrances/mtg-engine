package casting

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// facingOf returns how the spell cast that way is put on the stack: face down with morph, and face up otherwise (702.37c).
func facingOf(way spellcast.Way) layers.Facing {
	if way.AlternativeCost == model.AlternativeCostKindMorph {
		return layers.CastWithMorph
	}
	return layers.FaceUp
}

// spellFace returns the face the card has as the spell cast that way, which everything asked of the spell's own text as it is cast reads: its copiable values in the form,
// or the face-down face, which has none of them (702.37c, 708.4).
func spellFace(w *world.State, id model.ObjectID, way spellcast.Way) *cardtext.Face {
	if face, down := facingOf(way).DownFace(); down {
		return face
	}
	return w.Layers.Copiable(w, id, way.Form)
}
