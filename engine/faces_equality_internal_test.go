package engine

import (
	"fmt"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestFacesDoAsTheGameDid checks that the faces do what the code of the game they replace does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestFacesDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "abilities granted", "abilities removed") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustAct(t, s, oldFaces.calls)
			if diff := mustCompare(t, s, oldFaces.run, newFaces.run); diff != "" {
				t.Errorf("%s: the old and the new code of the faces differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// faceCode is the code of one side: the old methods of the game, or those of its faces.
type faceCode struct {
	otherFace func(g *Game, id ObjectID) (model.Form, bool)
	setFace   func(g *Game, id ObjectID, face model.Form)
	transform func(g *Game, id ObjectID) bool
}

var oldFaces = faceCode{ //nolint:gochecknoglobals // a read-only table of the test
	otherFace: (*Game).otherFace,
	setFace:   (*Game).setFace,
	transform: (*Game).transform,
}

var newFaces = faceCode{ //nolint:gochecknoglobals // a read-only table of the test
	otherFace: func(g *Game, id ObjectID) (model.Form, bool) { return g.faces.otherFace((*facesPort)(g), id) },
	setFace:   func(g *Game, id ObjectID, face model.Form) { g.faces.setFace((*facesPort)(g), id, face) },
	transform: func(g *Game, id ObjectID) bool { return g.faces.transform((*facesPort)(g), id) },
}

func (code faceCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// calls makes the permanents the calls are about, and returns them.
func (code faceCode) calls(g *Game) []call {
	p, _ := inGamePlayers(g)
	docent := PutOntoBattlefield(g, p, "Docent of Perfection")
	turned := PutOntoBattlefield(g, p, "Archangel Avacyn")
	code.setFace(g, turned, model.FormBackFace)
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	// The land face of a modal double-faced card whose other face is a sorcery (701.27e, 712.3).
	land := g.move(zoneMove{
		id: PutInHand(g, p, "Shatterskull Smashing")[0], enters: layers.ObjectState{Zone: zoneBattlefield, Controller: p, Form: model.FormBackFace},
	}).Became
	inHand := PutInHand(g, p, "Docent of Perfection")[0]
	calls := []call{
		{name: "read", do: func(c *Game) any {
			var read []string
			for _, id := range []ObjectID{docent, turned, bears, land, inHand} {
				face, ok := code.otherFace(c, id)
				read = append(read, fmt.Sprint(id, face, ok))
			}
			return read
		}},
		{name: "turn to the back face", acts: true, do: func(c *Game) any { code.setFace(c, docent, model.FormBackFace); return nil }},
		{name: "turn to the front face", acts: true, do: func(c *Game) any { code.setFace(c, turned, model.FormNormal); return nil }},
	}
	for _, tc := range []struct {
		name string
		id   ObjectID
		acts bool
	}{
		{name: "a front face", id: docent, acts: true},
		{name: "a back face", id: turned, acts: true},
		{name: "a single face", id: bears},
		{name: "a sorcery face", id: land},
		{name: "a card", id: inHand},
		{name: "no object", id: 100000},
		{name: "nothing", id: 0},
	} {
		calls = append(calls, call{name: "transform " + tc.name, acts: tc.acts, do: func(c *Game) any { return code.transform(c, tc.id) }})
	}
	return calls
}
