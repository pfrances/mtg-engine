package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// A double-faced permanent transforms, turning over to its other face (701.27, 712). The mechanic keeps nothing: which face is up is its object's.
// It asks the game for each thing that is another's, through the interfaces below.

// facesReading is what telling which face a permanent turns over to asks (712).
type facesReading interface {
	Entry(id ObjectID) *cardtext.Entry // the card of the object
	Form(id ObjectID) model.Form       // the face or form it has up
}

// turningOver is what turning a permanent over to a face asks (701.27c).
type turningOver interface {
	BeginSimultaneous()
	LayersChanged() // what the layers read has changed
	EndSimultaneous()
	SetForm(id ObjectID, form model.Form)
	Tick() cardtext.Timestamp // a new timestamp (613.7g)
	SetTimestamp(id ObjectID, at cardtext.Timestamp)
}

// transforming is what transforming a permanent asks (701.27a).
type transforming interface {
	facesReading
	turningOver
	IsPermanent(id ObjectID) bool // on the battlefield
	CountTransformation(id ObjectID)
	Record(e model.Event)
}

// faces is the turning over of double-faced permanents.
type faces struct{}

// otherFace returns the form the permanent turns over to when it transforms (701.27a): the back face of its double-faced card if its front face is up,
// the front one, [model.FormNormal], if the back face is. ok is false for a permanent that isn't a double-faced one (701.27d).
func (faces) otherFace(g facesReading, id ObjectID) (face model.Form, ok bool) {
	if _, ok := g.Entry(id).Form(model.FormBackFace); !ok {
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

// setFace turns the permanent over to the face, [model.FormNormal] for the front one: the object is the same, only the face it starts from in the layers (613.1) is another (701.27c, 712.15).
// What the layers read of the battlefield has changed, so the static abilities of the face now up apply and those of the one down no longer do,
// with the new timestamp the permanent receives (613.7g; 613.7f once face-down exists, #125).
func (faces) setFace(g turningOver, id ObjectID, face model.Form) {
	g.BeginSimultaneous() // the change and what it has the layers read are one event
	defer g.EndSimultaneous()
	defer g.LayersChanged() // deferred calls rather than a closure, which would escape through the port
	g.SetForm(id, face)
	g.SetTimestamp(id, g.Tick())
}

// transform transforms the permanent (701.27a), and reports whether it did: nothing happens to what isn't a double-faced permanent (701.27d),
// or whose other face is an instant or sorcery face (701.27e).
func (f faces) transform(g transforming, id ObjectID) bool {
	if !g.IsPermanent(id) {
		return false
	}
	face, ok := f.otherFace(g, id)
	if !ok {
		return false
	}
	if t := layers.FaceIn(g.Entry(id), face).Types; t.Has(CardTypeInstant) || t.Has(CardTypeSorcery) {
		return false
	}
	g.BeginSimultaneous() // it transforms and the event is recorded as one
	defer g.EndSimultaneous()
	f.setFace(g, id, face)
	g.CountTransformation(id)
	g.Record(model.Transformed{Object: id})
	return true
}
