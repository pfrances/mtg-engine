package engine

import (
	"mtg-engine/model"
)

// otherFace returns the form the permanent turns over to when it transforms (701.27a): the back face of its double-faced card if its front face is up,
// the front one, "", if the back face is. ok is false for a permanent that isn't a double-faced one (701.27d).
func (g *Game) otherFace(id ObjectID) (face model.Form, ok bool) {
	o := &g.objects[id]
	back, ok := g.cards[o.card].entry.backFace()
	switch {
	case !ok:
		return "", false
	case o.form == "":
		return back.name, true
	case o.form == back.name:
		return "", true
	}
	return "", false
}

// setFace turns the permanent over to the face, "" for the front one: the object is the same, only the face it starts from in the layers (613.1) is another (701.27c, 712.15).
// What the layers read of the battlefield has changed, so the static abilities of the face now up apply and those of the one down no longer do.
func (g *Game) setFace(id ObjectID, face model.Form) {
	defer g.changingLayers()()
	g.objects[id].form = face
}

// transform transforms the permanent (701.27a), and reports whether it did: nothing happens to what isn't a double-faced permanent (701.27d),
// or whose other face is an instant or sorcery face (701.27e).
func (g *Game) transform(id ObjectID) bool {
	if g.permanent(id) == nil {
		return false
	}
	face, ok := g.otherFace(id)
	if !ok {
		return false
	}
	if t := g.faceOf(g.objects[id].card, face).Types; t.Has(CardTypeInstant) || t.Has(CardTypeSorcery) {
		return false
	}
	g.beginSimultaneous() // it transforms and the event is recorded as one
	defer g.endSimultaneous()
	g.setFace(id, face)
	g.objects[id].turnedOver++
	g.record(model.Transformed{Object: id})
	return true
}
