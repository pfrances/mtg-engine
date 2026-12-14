package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestLibraryDoesAsTheGameDid checks that the library does what the code of the game it replaces does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestLibraryDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "a turn with much to end", "no maximum hand size this turn", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustAct(t, s, oldLibrary.calls)
			if diff := mustCompare(t, s, oldLibrary.run, newLibrary.run); diff != "" {
				t.Errorf("%s: the old and the new code of the library differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// libraryCode is the code of one side: the old methods of the game, or those of its library.
type libraryCode struct {
	cards            func(g *Game, p PlayerID) []ObjectID
	size             func(g *Game, p PlayerID) int
	draw             func(g *Game, p PlayerID) (model.LeftZone, bool)
	shuffle          func(g *Game, p PlayerID)
	putInOrder       func(g *Game, ordered []ObjectID, bottom bool) []model.LeftZone
	search           func(g *Game, p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID
	discardToMaximum func(g *Game, p PlayerID)
}

var oldLibrary = libraryCode{ //nolint:gochecknoglobals // a read-only table of the test
	cards:            (*Game).Library,
	size:             (*Game).LibrarySize,
	draw:             (*Game).draw,
	shuffle:          (*Game).shuffle,
	putInOrder:       (*Game).putInOrder,
	search:           (*Game).search,
	discardToMaximum: (*Game).discardToMaximumHandSize,
}

var newLibrary = libraryCode{ //nolint:gochecknoglobals // a read-only table of the test
	cards:   func(g *Game, p PlayerID) []ObjectID { return g.library.cards((*libraryPort)(g), p) },
	size:    func(g *Game, p PlayerID) int { return g.library.size((*libraryPort)(g), p) },
	draw:    func(g *Game, p PlayerID) (model.LeftZone, bool) { return g.library.draw((*libraryPort)(g), p) },
	shuffle: func(g *Game, p PlayerID) { g.library.shuffle((*libraryPort)(g), p) },
	putInOrder: func(g *Game, ordered []ObjectID, bottom bool) []model.LeftZone {
		return g.library.putInOrder((*libraryPort)(g), ordered, bottom)
	},
	search: func(g *Game, p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID {
		return g.library.search((*libraryPort)(g), p, f, resolving)
	},
	discardToMaximum: func(g *Game, p PlayerID) { g.library.discardToMaximumHandSize((*libraryPort)(g), p) },
}

func (code libraryCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// calls makes the objects the calls are about, and returns them.
func (code libraryCode) calls(g *Game) []call {
	p, q := inGamePlayers(g)
	// p has too many cards, q none to draw, and a library with something to find and to arrange.
	PutInHand(g, p, slices.Repeat([]string{"Island"}, 9)...)
	PutOnTopOfLibrary(g, p, "Grizzly Bears", "Forest", "Island", "Hill Giant")
	for _, id := range slices.Clone(g.objects.byOwner[q].library) {
		g.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneExile}})
	}
	hand := slices.Clone(g.objects.byOwner[p].hand)
	calls := []call{
		{name: "read", do: func(c *Game) any {
			var read []string
			for i := PlayerID(-1); i <= c.players.Count(); i++ {
				read = append(read, fmt.Sprint(i, code.cards(c, i), code.size(c, i)))
			}
			return read
		}},
		{name: "draw", acts: true, do: func(c *Game) any { left, ok := code.draw(c, p); return fmt.Sprint(left, ok) }},
		{name: "draw from an empty library", acts: true, do: func(c *Game) any { left, ok := code.draw(c, q); return fmt.Sprint(left, ok) }},
		{name: "shuffle", acts: true, do: func(c *Game) any { code.shuffle(c, p); return nil }},
		{name: "on top", acts: true, do: func(c *Game) any { return code.putInOrder(c, hand[:3], false) }},
		{name: "on the bottom", acts: true, do: func(c *Game) any { return code.putInOrder(c, hand[:3], true) }},
		{name: "discard", acts: !g.effects.maximumHandSize((*effectsPort)(g), p).NoMaximum, do: func(c *Game) any { code.discardToMaximum(c, p); return nil }},
		{name: "discard from an empty hand", do: func(c *Game) any {
			for _, id := range slices.Clone(c.objects.byOwner[p].hand) {
				c.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneExile}})
			}
			code.discardToMaximum(c, p)
			return nil
		}},
	}
	for _, tc := range []struct {
		name  string
		f     ObjectFilter
		finds bool // it finds cards among which the player chooses
	}{
		{name: "for any card", finds: true},
		{name: "for a creature", f: ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, finds: true},
		{name: "for a planeswalker", f: ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker)}},
		{name: "for this", f: ObjectFilter{This: true}},
	} {
		calls = append(calls, call{name: "search " + tc.name, acts: tc.finds, do: func(c *Game) any { return code.search(c, p, tc.f, hand[0]) }})
	}
	return append(calls, call{name: "search an empty library", do: func(c *Game) any { return code.search(c, q, ObjectFilter{}, 0) }})
}
