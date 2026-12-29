// Package doublefaced turns double-faced permanents over to their other face: they transform (701.27, 712).
// It keeps nothing: which face is up is the permanent's object's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package doublefaced

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// reading is what telling which face a permanent turns over to asks (712).
type reading interface {
	Entry(id model.ObjectID) *cardtext.Entry // the card of the object
	Form(id model.ObjectID) model.Form       // the face or form it has up
	Facing(id model.ObjectID) layers.Facing  // whether it is face down
}

// turningOver is what turning a permanent over to a face asks (701.27c).
type turningOver interface {
	BeginSimultaneous()
	LayersChanged() // what the layers read has changed
	EndSimultaneous()
	SetForm(id model.ObjectID, form model.Form)
	Tick() cardtext.Timestamp // a new timestamp (613.7g)
	SetTimestamp(id model.ObjectID, at cardtext.Timestamp)
}

// transforming is what transforming a permanent asks (701.27a).
type transforming interface {
	reading
	turningOver
	IsPermanent(id model.ObjectID) bool // on the battlefield
	CountTransformation(id model.ObjectID)
	Record(e model.Event)
}

// OtherFace returns the form the permanent turns over to when it transforms (701.27a): the back face of its double-faced card if its front face is up,
// the front one, [model.FormNormal], if the back face is. ok is false for a permanent that isn't a double-faced one (701.27d), or that is face down (712.12a).
func OtherFace(g reading, id model.ObjectID) (face model.Form, ok bool) {
	if _, ok := g.Entry(id).Form(model.FormBackFace); !ok || g.Facing(id) != layers.FaceUp {
		return model.FormNormal, false
	}
	switch g.Form(id) {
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
func SetFace(g turningOver, id model.ObjectID, face model.Form) {
	g.BeginSimultaneous() // the change and what it has the layers read are one event
	defer g.EndSimultaneous()
	defer g.LayersChanged() // deferred calls rather than a closure, which would escape through the port
	g.SetForm(id, face)
	g.SetTimestamp(id, g.Tick())
}

// Transform transforms the permanent (701.27a), and reports whether it did: nothing happens to what isn't a double-faced permanent (701.27d),
// one that is face down (712.12a), or whose other face is an instant or sorcery face (701.27e).
func Transform(g transforming, id model.ObjectID) bool {
	if !g.IsPermanent(id) {
		return false
	}
	face, ok := OtherFace(g, id)
	if !ok {
		return false
	}
	if t := layers.FaceIn(g.Entry(id), face).Types; t.Has(model.CardTypeInstant) || t.Has(model.CardTypeSorcery) {
		return false
	}
	g.BeginSimultaneous() // it transforms and the event is recorded as one
	defer g.EndSimultaneous()
	SetFace(g, id, face)
	g.CountTransformation(id)
	g.Record(model.Transformed{Object: id})
	return true
}
