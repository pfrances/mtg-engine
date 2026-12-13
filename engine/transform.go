package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// otherFace returns the form the permanent turns over to when it transforms (701.27a): the back face of its double-faced card if its front face is up,
// the front one, [model.FormNormal], if the back face is. ok is false for a permanent that isn't a double-faced one (701.27d).
func (g *Game) otherFace(id ObjectID) (face model.Form, ok bool) {
	o := &g.objects.byID[id]
	if _, ok := g.objects.cards[o.card].entry.Form(model.FormBackFace); !ok {
		return model.FormNormal, false
	}
	switch o.Form {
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
// with the new timestamp the permanent receives (613.7g).
func (g *Game) setFace(id ObjectID, face model.Form) {
	defer g.settling.changingLayers((*settlingPort)(g))()
	g.objects.byID[id].Form = face
	g.restamp(id)
}

// transform transforms the permanent (701.27a), and reports whether it did: nothing happens to what isn't a double-faced permanent (701.27d),
// or whose other face is an instant or sorcery face (701.27e).
func (g *Game) transform(id ObjectID) bool {
	if g.objects.permanent(id) == nil {
		return false
	}
	face, ok := g.otherFace(id)
	if !ok {
		return false
	}
	if t := layers.FaceIn(g.objects.cards[g.objects.byID[id].card].entry, face).Types; t.Has(CardTypeInstant) || t.Has(CardTypeSorcery) {
		return false
	}
	g.batch.begin() // it transforms and the event is recorded as one
	defer g.batch.end((*batchPort)(g))
	g.setFace(id, face)
	g.objects.byID[id].turnedOver++
	g.batch.record((*batchPort)(g), model.Transformed{Object: id})
	return true
}
