// Package libraries draws cards from libraries (121), replaced draws included (614.11) and miracle offered (702.94a), puts cards into them at a position (401.4, 401.7),
// reveals them until a card is found (701.20a), searches them for cards (701.23) and shuffles them (701.24).
// It keeps nothing: the libraries are the objects', and the random source is the game's.
// It reads and writes the state the mechanics share, and asks for what is another's through [Asks].
package libraries

import (
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// knowing is what the players learn and forget of the cards as a library is looked at, revealed from and reordered (400.2, 701.20, 701.23, 701.24a).
type knowing interface {
	Look(p model.PlayerID, ids []model.ObjectID) // which the others don't see
	Reveal(ids []model.ObjectID)                 // to every player
	PutInRandomOrder(cards []model.ObjectID)     // the players forget where each is (401.4)
	Shuffled(p model.PlayerID)                   // the players forget the library
	Revealed(id model.ObjectID) bool             // a card of a library is revealed
	Reordered(id model.ObjectID) model.ObjectID  // a revealed card becomes a new object (701.20d)
}

// Asks is what the libraries ask of the others.
type Asks interface {
	eventbatch.Closing
	replacement.Asks // of a draw that is replaced (614.11)
	knowing
	Move(m objects.ZoneChange) model.LeftZone
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
	Choose(c choices.Choice) []choices.Option
	Random() *rand.Rand // the game's random source
	TriggerReflexive(source model.ObjectID, you model.PlayerID, reflexive model.ReflexiveTriggering)
}

// Cards returns the objects in the player's library, the top one last (401.2); nil for an ID no player has.
func Cards(w *world.State, p model.PlayerID) []model.ObjectID {
	if !w.Players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(w.Objects.Library(p))
}

// Draw has the player draw a card, or do what the replacement effects have them do instead (614.11), and appends to drawn what happened to each card they drew.
func Draw(w *world.State, g Asks, p model.PlayerID, drawn []model.LeftZone) []model.LeftZone {
	return propose(w, g, p, drawn, replacement.Opportunities{})
}

// propose proposes a draw of one card to the replacement effects that haven't had their opportunity, and does what it becomes, each card of several being proposed in turn (121.2).
func propose(w *world.State, g Asks, p model.PlayerID, drawn []model.LeftZone, had replacement.Opportunities) []model.LeftZone {
	// The draw is replaced even if there is no card to draw (121.6a).
	e, had := replacement.Draw(w, g, model.ProposedDraw{Player: p, Cards: 1, FirstOfDrawStep: firstOfDrawStep(w, p)}, had)
	switch {
	case e.Instead != nil:
		revealUntil(w, g, p, e.Instead.Card)
	case e.Cards == 1:
		if left, ok := draw(w, g, p); ok {
			drawn = append(drawn, left)
		}
	default:
		for range e.Cards {
			drawn = propose(w, g, p, drawn, had)
		}
	}
	return drawn
}

// firstOfDrawStep reports whether a draw of player p is the first they make in their draw step (504.1).
func firstOfDrawStep(w *world.State, p model.PlayerID) bool {
	return w.Turn.Step() == model.StepDraw && w.Turn.Active() == p && !w.Players.DrewInStep(p)
}

// draw moves the top card of the player's library to their hand (121.1), records that they drew it (603.2) and returns what happened;
// ok is false if they drew none, as with no card there, which the player is noted to have tried (121.4).
func draw(w *world.State, g Asks, p model.PlayerID) (left model.LeftZone, ok bool) {
	cards := w.Objects.LibraryCards(p)
	if len(cards) == 0 {
		w.Players.NoteDrawFromEmpty(p)
		return left, false
	}
	top := cards[len(cards)-1]
	left = g.Move(objects.ZoneChange{ID: top, Enters: layers.ObjectState{Zone: model.ZoneHand}})
	if left.To != model.ZoneHand { // one put elsewhere instead, as a commander may be (903.9b), isn't drawn (121.1)
		return left, false
	}
	nth := w.Players.DrewCard(p)
	w.Record(model.Drawn{Player: p, Nth: nth, Card: left.Became}, g)
	if nth == 1 {
		offerMiracle(w, g, p, left.Became)
	}
	return left, true
}

// Shuffle randomizes the order of player p's library (701.24a).
func Shuffle(w *world.State, g Asks, p model.PlayerID) {
	library := w.Objects.Library(p)
	g.Random().Shuffle(len(library), func(i, j int) { library[i], library[j] = library[j], library[i] })
	g.Shuffled(p)
}

// ArrangeTop puts the cards of player p's library that are among ids on top of it, in that order, the first one on top (401.4): a revealed card it reorders becomes a new object ([renewReordered]).
// The reorder is a batch, at whose close what is shown on top is noted (401.5): one inside a larger event notes nothing until that event ends.
func ArrangeTop(w *world.State, g Asks, p model.PlayerID, ids []model.ObjectID) {
	w.Batch.Begin()
	defer w.End(g)
	revealed := revealedPlaces(w, g, ids)
	w.Objects.ArrangeTop(p, ids)
	renewReordered(w, g, revealed)
}

// PutInOrder puts the cards into their owners' libraries at the position at once, the first one the highest of those that go to the same one (401.4).
// A revealed card of a library that it reorders there becomes a new object ([renewReordered]), which what it returns says it became.
func PutInOrder(w *world.State, g Asks, ordered []model.ObjectID, at model.LibraryPosition) []model.LeftZone {
	ms := make([]objects.ZoneChange, len(ordered))
	for i, id := range ordered {
		ms[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}, Position: at}
	}
	revealed := revealedPlaces(w, g, ordered)
	moved := g.MoveAll(ms)
	renewed := renewReordered(w, g, revealed)
	for _, r := range renewed {
		moved[slices.IndexFunc(moved, func(left model.LeftZone) bool { return left.Object == r.Object })].Became = r.Became
	}
	return moved
}

// place is where a card is in its owner's library, counted from the bottom.
type place struct {
	card model.ObjectID
	at   int
}

// revealedPlaces returns where each revealed card among ids is in its library, before they are reordered.
func revealedPlaces(w *world.State, g Asks, ids []model.ObjectID) []place {
	var places []place
	for _, id := range ids {
		if g.Revealed(id) {
			places = append(places, place{card: id, at: slices.Index(w.Objects.Library(w.Owner(id)), id)})
		}
	}
	return places
}

// renewReordered has each of the revealed cards no longer where it was in its library stop being revealed and become a new object (701.20d): one left where it was isn't reordered.
// It returns those renewed, with the object each was.
func renewReordered(w *world.State, g Asks, revealed []place) []model.LeftZone {
	var renewed []model.LeftZone
	for _, r := range revealed {
		if at := slices.Index(w.Objects.Library(w.Owner(r.card)), r.card); at >= 0 && at != r.at {
			renewed = append(renewed, model.LeftZone{Object: r.card, Became: g.Reordered(r.card)})
		}
	}
	return renewed
}

// PutInRandomOrder is [PutInOrder] for cards a text has put there in a random order, rather than one their owner chooses (401.4). It reorders the cards given.
func PutInRandomOrder(w *world.State, g Asks, cards []model.ObjectID, at model.LibraryPosition) []model.LeftZone {
	g.Random().Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	moved := PutInOrder(w, g, cards, at)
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
func Search(w *world.State, g Asks, p model.PlayerID, n int, f model.ObjectFilter, resolving model.ObjectID) []model.ObjectID {
	g.Look(p, w.Objects.Library(p))
	var matching []model.ObjectID
	for _, id := range w.Objects.LibraryCards(p) {
		v := w.View(0, p)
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
