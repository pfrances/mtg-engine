// Package doublefaced turns double-faced permanents over to their other face: they transform (701.27, 712).
// It keeps nothing: which face is up is the permanent's object's.
// It reads and writes the state the mechanics share ([world.State]), and asks nothing of the other mechanics: what it records is closed by the [eventbatch.Closing] it is given.
package doublefaced

import (
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// OtherFace returns the form the permanent turns over to when it transforms (701.27a): the back face of its double-faced card if its front face is up,
// the front one, [model.FormNormal], if the back face is. ok is false for a permanent that isn't a double-faced one (701.27d), or that is face down (712.12a).
func OtherFace(w *world.State, id model.ObjectID) (face model.Form, ok bool) {
	if _, ok := w.Objects.Entry(id).Form(model.FormBackFace); !ok || w.Objects.Object(id).Facing != layers.FaceUp {
		return model.FormNormal, false
	}
	switch w.Objects.Object(id).Form {
	case model.FormNormal:
		return model.FormBackFace, true
	case model.FormBackFace:
		return model.FormNormal, true
	case model.FormLeftHalf, model.FormRightHalf, model.FormFused, model.FormAdventure, model.FormPrototyped:
	}
	return model.FormNormal, false
}

// SetFace turns the permanent over to the face, [model.FormNormal] for the front one: the object is the same, only the face it starts from in the layers (613.1) is another (701.27c, 712.15).
// What the layers read of the battlefield has changed, so the static abilities of the face now up apply and those of the one down no longer do,
// with the new timestamp the permanent receives (613.7g).
func SetFace(w *world.State, g eventbatch.Closing, id model.ObjectID, face model.Form) {
	w.Batch.Begin() // the change and what it has the layers read are one event
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.SetForm(id, face)
	w.Objects.SetTimestamp(id, w.Layers.Tick()) // 613.7g
}

// Transform transforms the permanent (701.27a), and reports whether it did: nothing happens to what isn't a double-faced permanent (701.27d),
// one that is face down (712.12a), or whose other face is an instant or sorcery face (701.27e).
func Transform(w *world.State, g eventbatch.Closing, id model.ObjectID) bool {
	if w.Objects.Permanent(id) == nil { // not on the battlefield
		return false
	}
	face, ok := OtherFace(w, id)
	if !ok {
		return false
	}
	if t := layers.FaceIn(w.Objects.Entry(id), face).Types; t.Has(model.CardTypeInstant) || t.Has(model.CardTypeSorcery) {
		return false
	}
	w.Batch.Begin() // it transforms and the event is recorded as one
	defer w.End(g)
	SetFace(w, g, id, face)
	w.Objects.CountTransformation(id)
	w.Record(model.Transformed{Object: id}, g)
	return true
}
