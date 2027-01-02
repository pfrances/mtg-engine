package knowing

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// granted is a card that whoever controls the source, the permanent that exiled it face down, may look at (702.75a).
type granted struct {
	card, source model.ObjectID
}

// LetControllerLook has whoever controls the source, while it is on the battlefield, look at the card, while it is exiled face down (702.75a).
func (k *Knowledge) LetControllerLook(card, source model.ObjectID) {
	k.granted = append(k.granted, granted{card: card, source: source})
}

// noteControllers has the player who controls each source know the card it lets them look at, which they go on looking at whoever controls the source next (406.3).
func (k *Knowledge) noteControllers(w *world.State) {
	k.granted = slices.DeleteFunc(k.granted, func(e granted) bool { return !w.Objects.Exists(e.card) })
	for _, e := range k.granted {
		if w.Objects.Permanent(e.source) != nil && w.Objects.Object(e.card).Facing == layers.ExiledFaceDown {
			k.learn(w.Controller(e.source), e.card)
			k.allow(w.Controller(e.source), e.card)
		}
	}
}
