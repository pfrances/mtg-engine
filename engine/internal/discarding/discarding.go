// Package discarding has a player discard cards from their hand (701.9): one as a cost asks, or down to their maximum hand size (514.1).
// It keeps nothing: the hands and the graveyards are the objects'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package discarding

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// cardDiscarding is what discarding a card asks (701.9a).
type cardDiscarding interface {
	Move(m objects.ZoneChange) model.LeftZone
}

// Card has the card, in its owner's hand, discarded: put into their graveyard (701.9a).
func Card(g cardDiscarding, id model.ObjectID) {
	g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
}

// handDiscarding is what discarding down to the maximum hand size asks (514.1).
type handDiscarding interface {
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
	MaximumHandSize(p model.PlayerID) model.HandSize
	cardDiscarding
	Choose(c choosing.Choice) []choosing.Option
	BeginSimultaneous()
	EndSimultaneous()
}

// ToMaximumHandSize has the player discard cards of their hand, which they choose (701.9b), until it holds no more than their maximum hand size (514.1, 402.2).
// They are discarded as one action, the player choosing all of them first (514.1).
func ToMaximumHandSize(g handDiscarding, p model.PlayerID) {
	held := len(g.HandOf(p))
	if held == 0 {
		return // no maximum is below 0, so the rules in force are read only for a hand that holds a card
	}
	size := g.MaximumHandSize(p)
	if size.NoMaximum || held <= size.Cards {
		return
	}
	excess := held - size.Cards
	discard := choosing.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionDiscard}, Options: choosing.ObjectOptions(g.HandOf(p)), Least: excess, Most: excess}
	g.BeginSimultaneous()
	for _, o := range g.Choose(discard) {
		Card(g, o.Object)
	}
	g.EndSimultaneous()
}
