package libraries

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// revealing is what revealing cards from the top of a library until one is sought asks.
type revealing interface {
	held
	randomlyArranging
	viewing
	Move(m objects.ZoneChange) model.LeftZone
}

// revealUntil has player p reveal cards from the top of their library until they reveal one the filter matches (701.20a), put it into their hand, which doesn't draw it (121.5),
// and put the others revealed this way on the bottom of their library in a random order: all of them if no card matches. Revealing shows nothing, as the engine has no hidden information.
// TODO(#113): show the cards revealed, once a player sees only what they may.
func revealUntil(g revealing, p model.PlayerID, sought model.ObjectFilter) {
	var others []model.ObjectID
	found := model.ObjectID(0)
	v := g.View(0, p)
	for _, id := range slices.Backward(g.LibraryOf(p)) {
		if sought.Matches(v, v.Object(id)) {
			found = id
			break
		}
		others = append(others, id)
	}
	if found != 0 {
		g.Move(objects.ZoneChange{ID: found, Enters: layers.ObjectState{Zone: model.ZoneHand}})
	}
	PutInRandomOrder(g, others, model.LibraryPositionBottom)
}
