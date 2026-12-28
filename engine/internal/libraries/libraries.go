// Package libraries draws cards from libraries (121), puts cards into them at a position (401.4, 401.7), searches them for cards (701.23) and shuffles them (701.24).
// It keeps nothing: the libraries are the objects', and the random source is the game's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package libraries

import (
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// held is what reading a library asks.
type held interface {
	LibraryOf(p model.PlayerID) []model.ObjectID // the objects in the player's library, the top one last (401.2): not to be kept
}

// reading is what answering a referee about a library asks.
type reading interface {
	held
	IsPlayer(p model.PlayerID) bool
}

// drawing is what drawing a card asks (121.1).
type drawing interface {
	held
	FirstOfDrawStep(p model.PlayerID) bool               // 504.1
	ReplaceDraw(e model.ProposedDraw) model.ProposedDraw // 614.11
	NoteDrawFromEmpty(p model.PlayerID)                  // the player loses as state-based actions are next performed (704.5b)
	Move(m objects.ZoneChange) model.LeftZone
	DrewCard(p model.PlayerID) int // returns which of the cards the player has drawn this turn it is (121.2)
	Record(e model.Event)          // 603.2
}

// shuffling is what shuffling a library asks (701.24a).
type shuffling interface {
	held
	Random() *rand.Rand // the game's random source
}

// arranging is what putting cards into libraries asks (401.4).
type arranging interface {
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// searching is what searching a library asks (701.23a).
type searching interface {
	held
	View(source model.ObjectID, you model.PlayerID) model.View // the game as the source sees it for the player
	Choose(c choosing.Choice) []choosing.Option
}

// Cards returns the objects in the player's library, the top one last (401.2); nil for an ID no player has.
func Cards(g reading, p model.PlayerID) []model.ObjectID {
	if !g.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.LibraryOf(p))
}

// Size returns how many cards the player's library holds; 0 for an ID no player has.
func Size(g reading, p model.PlayerID) int {
	if !g.IsPlayer(p) {
		return 0
	}
	return len(g.LibraryOf(p))
}

// Draw has the player draw a card, or as many as the replacement effects have them draw instead (614.11), one at a time (121.2), and appends to drawn what happened to each card they drew.
func Draw(g drawing, p model.PlayerID, drawn []model.LeftZone) []model.LeftZone {
	// The draw is replaced even if there is no card to draw (121.6a).
	for range g.ReplaceDraw(model.ProposedDraw{Player: p, Cards: 1, FirstOfDrawStep: g.FirstOfDrawStep(p)}).Cards {
		if left, ok := draw(g, p); ok {
			drawn = append(drawn, left)
		}
	}
	return drawn
}

// draw moves the top card of the player's library to their hand (121.1), records that they drew it (603.2) and returns what happened;
// ok is false if they drew none, as with no card there, which the player is noted to have tried (121.4).
func draw(g drawing, p model.PlayerID) (left model.LeftZone, ok bool) {
	library := g.LibraryOf(p)
	if len(library) == 0 {
		g.NoteDrawFromEmpty(p)
		return left, false
	}
	top := library[len(library)-1]
	left = g.Move(objects.ZoneChange{ID: top, Enters: layers.ObjectState{Zone: model.ZoneHand}})
	if left.To != model.ZoneHand { // one put elsewhere instead, as a commander may be (903.9b), isn't drawn (121.1)
		return left, false
	}
	g.Record(model.Drawn{Player: p, Nth: g.DrewCard(p)})
	return left, true
}

// Shuffle randomizes the order of player p's library (701.24a).
func Shuffle(g shuffling, p model.PlayerID) {
	library := g.LibraryOf(p)
	g.Random().Shuffle(len(library), func(i, j int) { library[i], library[j] = library[j], library[i] })
}

// PutInOrder puts the cards into their owners' libraries at the position at once, the first one the highest of those that go to the same one (401.4).
func PutInOrder(g arranging, ordered []model.ObjectID, at model.LibraryPosition) []model.LeftZone {
	ms := make([]objects.ZoneChange, len(ordered))
	for i, id := range ordered {
		ms[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}, Position: at}
	}
	return g.MoveAll(ms)
}

// Search has player p search their library for n cards matching the filter (701.23a) and returns those they find.
// A search for cards with a stated quality may find fewer, or none, even if the library holds more (701.23b); one for any cards finds n, or all there are (701.23d).
// A negative n is 0 (107.1b). A filter about "this" matches no card, as a search has no source.
func Search(g searching, p model.PlayerID, n int, f model.ObjectFilter, resolving model.ObjectID) []model.ObjectID {
	var matching []model.ObjectID
	for _, id := range g.LibraryOf(p) {
		v := g.View(0, p)
		if f.Matches(v, v.Object(id)) {
			matching = append(matching, id)
		}
	}
	most := min(len(matching), max(n, 0))
	c := choosing.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: choosing.ObjectOptions(matching), Least: most, Most: most}
	if !f.IsZero() {
		c.Least = 0
	}
	var found []model.ObjectID
	for _, o := range g.Choose(c) {
		found = append(found, o.Object)
	}
	return found
}
