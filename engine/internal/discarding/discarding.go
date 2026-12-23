// Package discarding has players discard cards from their hands (701.9): those an instruction asks for, those a cost does, or down to their maximum hand size (514.1).
// It keeps nothing: the hands and the graveyards are the objects'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package discarding

import (
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// cardDiscarding is what discarding cards asks (701.9a).
type cardDiscarding interface {
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
	Number() int                               // the turn's
	MarkDiscarded(id model.ObjectID, turn int) // of the card the discard made
}

// Cards has the cards, each in its owner's hand, discarded at once (608.2f): put into their graveyards (701.9a). Each card the discard makes is marked with the turn,
// which "if you discarded it this turn" reads (702.187b). It returns what was discarded.
func Cards(g cardDiscarding, ids ...model.ObjectID) []model.LeftZone {
	moves := make([]objects.ZoneChange, len(ids))
	for i, id := range ids {
		moves[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}
	}
	discarded := g.MoveAll(moves)
	turn := g.Number()
	for _, id := range model.Became(discarded) {
		g.MarkDiscarded(id, turn)
	}
	return discarded
}

// choosingCards is what a player's choosing the cards they discard asks (701.9b).
type choosingCards interface {
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
	Choose(c choosing.Choice) []choosing.Option
}

// picking is what picking the cards an instruction has a player discard asks.
type picking interface {
	choosingCards
	Random() *rand.Rand // the game's random source
}

// instructedDiscarding is what an instruction to discard asks.
type instructedDiscarding interface {
	picking
	cardDiscarding
}

// Instructed has each of the players, in the order given, discard cards of their hand as how says, the spell or ability resolving having them: each picks theirs in turn,
// then all of them are discarded at once (101.4, 608.2f). It returns what was discarded.
func Instructed(g instructedDiscarding, players []model.PlayerID, how model.Discarding, resolving model.ObjectID) []model.LeftZone {
	var ids []model.ObjectID
	for _, p := range players {
		ids = append(ids, pick(g, p, how, resolving)...)
	}
	return Cards(g, ids...)
}

// pick returns the cards of the player's hand that how has them discard: all of it if they hold no more than it says (609.3).
func pick(g picking, p model.PlayerID, how model.Discarding, resolving model.ObjectID) []model.ObjectID {
	held := len(g.HandOf(p))
	switch {
	case how.Hand || how.N >= held:
		return slices.Clone(g.HandOf(p))
	case how.N <= 0:
		return nil
	case how.AtRandom:
		hand := slices.Clone(g.HandOf(p))
		g.Random().Shuffle(held, func(i, j int) { hand[i], hand[j] = hand[j], hand[i] })
		return hand[:how.N]
	}
	return choose(g, p, how.N, resolving)
}

// choose has the player choose n cards of their hand to discard (701.9b).
func choose(g choosingCards, p model.PlayerID, n int, about model.ObjectID) []model.ObjectID {
	discard := choosing.Choice{Player: p, Object: about, Purpose: model.Purpose{Action: model.ActionDiscard}, Options: choosing.ObjectOptions(g.HandOf(p)), Least: n, Most: n}
	ids := make([]model.ObjectID, 0, n)
	for _, o := range g.Choose(discard) {
		ids = append(ids, o.Object)
	}
	return ids
}

// handSizing is what discarding down to the maximum hand size asks (514.1).
type handSizing interface {
	choosingCards
	cardDiscarding
	MaximumHandSize(p model.PlayerID) model.HandSize
}

// ToMaximumHandSize has the player discard cards of their hand, which they choose (701.9b), until it holds no more than their maximum hand size (514.1, 402.2).
// They are discarded as one action, the player choosing all of them first (514.1).
func ToMaximumHandSize(g handSizing, p model.PlayerID) {
	held := len(g.HandOf(p))
	if held == 0 {
		return // no maximum is below 0, so the rules in force are read only for a hand that holds a card
	}
	size := g.MaximumHandSize(p)
	if size.NoMaximum || held <= size.Cards {
		return
	}
	Cards(g, choose(g, p, held-size.Cards, 0)...)
}
