package libraries

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// revealUntil has player p reveal cards from the top of their library until they reveal one the filter matches (701.20a), put it into their hand, which doesn't draw it (121.5),
// and put the others revealed this way on the bottom of their library in a random order: all of them if no card matches.
func revealUntil(w *world.State, g Asks, p model.PlayerID, sought model.ObjectFilter) {
	var others []model.ObjectID
	found := model.ObjectID(0)
	v := w.View(0, p)
	for _, id := range slices.Backward(w.Objects.LibraryCards(p)) {
		if sought.Matches(v, v.Object(id)) {
			found = id
			break
		}
		others = append(others, id)
	}
	g.Reveal(others)
	if found != 0 {
		g.Reveal([]model.ObjectID{found})
		g.Move(objects.ZoneChange{ID: found, Enters: layers.ObjectState{Zone: model.ZoneHand}})
	}
	PutInRandomOrder(w, g, others, model.LibraryPositionBottom)
}
