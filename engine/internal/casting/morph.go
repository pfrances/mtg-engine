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

// spellFace returns the face the card has as the spell cast that way, which everything asked of the spell's own text as it is cast reads: its own text in the form,
// or the face-down face, which has none of them (702.37c, 708.4).
func spellFace(w *world.State, id model.ObjectID, way spellcast.Way) *cardtext.Face {
	if face, down := facingOf(way).DownFace(); down {
		return face
	}
	return ownText(w, id, way.Form)
}

// ownText returns the face of the card in the form, as casting it reads it: its copiable values (707.2), but for a card face down in exile, which has none
// and is turned face up just before it is announced (406.3a).
func ownText(w *world.State, id model.ObjectID, form model.Form) *cardtext.Face {
	if w.Objects.Object(id).Facing == layers.ExiledFaceDown {
		return layers.FaceIn(w.Objects.Entry(id), form)
	}
	return w.Layers.Copiable(w, id, form)
}
