package engine

import (
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// Cards are drawn from libraries (121), put on top of or under them (401.4), searched for in them (701.23) and shuffled (701.24), and a hand over its maximum size is discarded from (514.1).
// The mechanic keeps nothing: the libraries are the objects', and the random source is the game's.
// It asks the game for each thing that is another's, through the interfaces below.

// libraryHeld is what reading a library asks.
type libraryHeld interface {
	LibraryOf(p PlayerID) []ObjectID // the objects in the player's library, the top one last (401.2): not to be kept
}

// libraryReading is what answering a referee about a library asks.
type libraryReading interface {
	libraryHeld
	IsPlayer(p PlayerID) bool
}

// libraryDrawing is what drawing a card asks (121.1).
type libraryDrawing interface {
	libraryHeld
	NoteDrawFromEmpty(p PlayerID) // the player loses as state-based actions are next performed (704.5b)
	Move(m objects.ZoneMove) model.LeftZone
}

// libraryShuffling is what shuffling a library asks (701.24a).
type libraryShuffling interface {
	libraryHeld
	Random() *rand.Rand // the game's random source
}

// libraryArranging is what putting cards on top of or under libraries asks (401.4).
type libraryArranging interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	MoveAll(ms []objects.ZoneMove) []model.LeftZone
}

// librarySearching is what searching a library asks (701.23a).
type librarySearching interface {
	libraryHeld
	View(source ObjectID, you PlayerID) model.View // the game as the source sees it for the player
	Choose(c Choice) []Option
}

// handDiscarding is what discarding down to the maximum hand size asks (514.1).
type handDiscarding interface {
	HandOf(p PlayerID) []ObjectID // not to be kept
	MaximumHandSize(p PlayerID) model.HandSize
	Choose(c Choice) []Option
	BeginSimultaneous()
	Move(m objects.ZoneMove) model.LeftZone
	EndSimultaneous()
}

// library is the drawing, arranging, searching and shuffling of libraries, and the discarding from hands.
type library struct{}

// cards returns the objects in the player's library, the top one last (401.2); nil for an ID no player has.
func (library) cards(g libraryReading, p PlayerID) []ObjectID {
	if !g.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.LibraryOf(p))
}

// size returns how many cards the player's library holds; 0 for an ID no player has.
func (library) size(g libraryReading, p PlayerID) int {
	if !g.IsPlayer(p) {
		return 0
	}
	return len(g.LibraryOf(p))
}

// draw moves the top card of the player's library to their hand (121.1), and returns what happened; ok is false if there is none, which the player is noted to have tried (121.4).
func (library) draw(g libraryDrawing, p PlayerID) (left model.LeftZone, ok bool) {
	held := g.LibraryOf(p)
	if len(held) == 0 {
		g.NoteDrawFromEmpty(p)
		return left, false
	}
	top := held[len(held)-1]
	return g.Move(objects.ZoneMove{ID: top, Enters: layers.ObjectState{Zone: zoneHand}}), true
}

// shuffle randomizes the order of player p's library (701.24a).
func (library) shuffle(g libraryShuffling, p PlayerID) {
	held := g.LibraryOf(p)
	g.Random().Shuffle(len(held), func(i, j int) { held[i], held[j] = held[j], held[i] })
}

// putInOrder puts the cards on top of, or under, their owners' libraries at once, the first one the highest of those that go to the same one (401.4).
func (library) putInOrder(g libraryArranging, ordered []ObjectID, bottom bool) []model.LeftZone {
	if !bottom {
		ordered = slices.Clone(ordered) // each goes on top of those put before it, so the top one goes last
		slices.Reverse(ordered)
	}
	ms := make([]objects.ZoneMove, len(ordered))
	for i, id := range ordered {
		ms[i] = objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneLibrary}, Bottom: bottom}
	}
	return g.MoveAll(ms)
}

// search has player p search their library for a card matching the filter (701.23a) and returns the one they find; 0 if they find none.
// A search for a card with a stated quality may find none even if the library holds one (701.23b); a search for any card finds one if there is any (701.23d).
// A filter about "this" matches no card, as a search has no source.
func (library) search(g librarySearching, p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID {
	var found []ObjectID
	for _, id := range g.LibraryOf(p) {
		v := g.View(0, p)
		if f.Matches(v, v.Object(id)) {
			found = append(found, id)
		}
	}
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: choosing.ObjectOptions(found), Least: min(len(found), 1), Most: min(len(found), 1)}
	if !f.IsZero() {
		c.Least = 0
	}
	o, _ := choosing.First(g.Choose(c))
	return o.Object
}

// discardToMaximumHandSize has the player discard cards of their hand, which they choose (701.9b), until it holds no more than their maximum hand size (514.1, 402.2).
// They are discarded as one action, the player choosing all of them first (514.1).
func (library) discardToMaximumHandSize(g handDiscarding, p PlayerID) {
	held := len(g.HandOf(p))
	if held == 0 {
		return // no maximum is below 0, so the rules in force are read only for a hand that holds a card
	}
	size := g.MaximumHandSize(p)
	if size.NoMaximum || held <= size.Cards {
		return
	}
	excess := held - size.Cards
	discard := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionDiscard}, Options: choosing.ObjectOptions(g.HandOf(p)), Least: excess, Most: excess}
	g.BeginSimultaneous()
	for _, o := range g.Choose(discard) {
		g.Move(objects.ZoneMove{ID: o.Object, Enters: layers.ObjectState{Zone: zoneGraveyard}})
	}
	g.EndSimultaneous()
}
