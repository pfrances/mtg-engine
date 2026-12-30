// Package libraries draws cards from libraries (121), replaced draws included (614.11), puts cards into them at a position (401.4, 401.7), reveals them until a card
// is found (701.20a), searches them for cards (701.23) and shuffles them (701.24).
// It keeps nothing: the libraries are the objects', and the random source is the game's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package libraries

import (
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

// held is what reading a library asks.
type held interface {
	LibraryOf(p model.PlayerID) []model.ObjectID // the objects in the player's library, the top one last (401.2): not to be kept
}

// cardsHeld is what taking the cards of a library asks.
type cardsHeld interface {
	LibraryCards(p model.PlayerID) []model.ObjectID // the cards in the player's library, which a token there is none of (108.2b), the top one last: not to be kept
}

// reading is what answering a referee about a library asks.
type reading interface {
	held
	IsPlayer(p model.PlayerID) bool
}

// drawing is what drawing a card asks (121.1).
type drawing interface {
	revealing
	FirstOfDrawStep(p model.PlayerID) bool // 504.1
	// ReplaceDraw returns the draw as the replacement effects make it (614.11), had being the opportunities of the draw it is one of (616.1g).
	ReplaceDraw(e model.ProposedDraw, had replacement.Opportunities) (model.ProposedDraw, replacement.Opportunities)
	NoteDrawFromEmpty(p model.PlayerID) // the player loses as state-based actions are next performed (704.5b)
	DrewCard(p model.PlayerID) int      // returns which of the cards the player has drawn this turn it is (121.2)
	Record(e model.Event)               // 603.2
}

// shuffler is the randomness of an order.
type shuffler interface {
	Random() *rand.Rand // the game's random source
}

// shuffling is what shuffling a library asks (701.24a).
type shuffling interface {
	held
	shuffler
	Shuffled(p model.PlayerID) // the players forget the library
}

// arranging is what putting cards into libraries asks (401.4).
type arranging interface {
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// viewing is reading the game as a source sees it.
type viewing interface {
	View(source model.ObjectID, you model.PlayerID) model.View // the game as the source sees it for the player
}

// randomlyArranging is what putting cards into libraries in a random order asks (401.4).
type randomlyArranging interface {
	arranging
	shuffler
	PutInRandomOrder(cards []model.ObjectID) // the players forget where each is
}

// searching is what searching a library asks (701.23a).
type searching interface {
	held
	cardsHeld
	viewing
	Look(p model.PlayerID, ids []model.ObjectID) // which the others don't see
	Choose(c choices.Choice) []choices.Option
}

// Cards returns the objects in the player's library, the top one last (401.2); nil for an ID no player has.
func Cards(g reading, p model.PlayerID) []model.ObjectID {
	if !g.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.LibraryOf(p))
}

// Draw has the player draw a card, or do what the replacement effects have them do instead (614.11), and appends to drawn what happened to each card they drew.
func Draw(g drawing, p model.PlayerID, drawn []model.LeftZone) []model.LeftZone {
	return propose(g, p, drawn, replacement.Opportunities{})
}

// propose proposes a draw of one card to the replacement effects that haven't had their opportunity, and does what it becomes, each card of several being proposed in turn (121.2).
func propose(g drawing, p model.PlayerID, drawn []model.LeftZone, had replacement.Opportunities) []model.LeftZone {
	// The draw is replaced even if there is no card to draw (121.6a).
	e, had := g.ReplaceDraw(model.ProposedDraw{Player: p, Cards: 1, FirstOfDrawStep: g.FirstOfDrawStep(p)}, had)
	switch {
	case e.Instead != nil:
		revealUntil(g, p, e.Instead.Card)
	case e.Cards == 1:
		if left, ok := draw(g, p); ok {
			drawn = append(drawn, left)
		}
	default:
		for range e.Cards {
			drawn = propose(g, p, drawn, had)
		}
	}
	return drawn
}

// draw moves the top card of the player's library to their hand (121.1), records that they drew it (603.2) and returns what happened;
// ok is false if they drew none, as with no card there, which the player is noted to have tried (121.4).
func draw(g drawing, p model.PlayerID) (left model.LeftZone, ok bool) {
	cards := g.LibraryCards(p)
	if len(cards) == 0 {
		g.NoteDrawFromEmpty(p)
		return left, false
	}
	top := cards[len(cards)-1]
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
	g.Shuffled(p)
}

// PutInOrder puts the cards into their owners' libraries at the position at once, the first one the highest of those that go to the same one (401.4).
func PutInOrder(g arranging, ordered []model.ObjectID, at model.LibraryPosition) []model.LeftZone {
	ms := make([]objects.ZoneChange, len(ordered))
	for i, id := range ordered {
		ms[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}, Position: at}
	}
	return g.MoveAll(ms)
}

// PutInRandomOrder is [PutInOrder] for cards a text has put there in a random order, rather than one their owner chooses (401.4). It reorders the cards given.
func PutInRandomOrder(g randomlyArranging, cards []model.ObjectID, at model.LibraryPosition) []model.LeftZone {
	g.Random().Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	moved := PutInOrder(g, cards, at)
	put := make([]model.ObjectID, len(moved))
	for i, left := range moved {
		put[i] = left.Became
	}
	g.PutInRandomOrder(put)
	return moved
}

// Search has player p search their library, all of which they look at, for n cards matching the filter (701.23a) and returns those they find.
// A search for cards with a stated quality may find fewer, or none, even if the library holds more (701.23b); one for any cards finds n, or all there are (701.23d).
// A negative n is 0 (107.1b). A filter about "this" matches no card, as a search has no source.
func Search(g searching, p model.PlayerID, n int, f model.ObjectFilter, resolving model.ObjectID) []model.ObjectID {
	g.Look(p, g.LibraryOf(p))
	var matching []model.ObjectID
	for _, id := range g.LibraryCards(p) {
		v := g.View(0, p)
		if f.Matches(v, v.Object(id)) {
			matching = append(matching, id)
		}
	}
	most := min(len(matching), max(n, 0))
	c := choices.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: choosing.ObjectOptions(matching), Least: most, Most: most}
	if !f.IsZero() {
		c.Least = 0
	}
	var found []model.ObjectID
	for _, o := range g.Choose(c) {
		found = append(found, o.Object)
	}
	return found
}
