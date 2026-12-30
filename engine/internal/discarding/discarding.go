// Package discarding has players discard cards from their hands (701.9): those an instruction asks for, those a cost does, or down to their maximum hand size (514.1).
// It keeps nothing: the hands and the graveyards are the objects'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package discarding

import (
	"math/rand/v2"

	"mtg-engine/engine/choices"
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

// Cards has the cards, each in its owner's hand, discarded at once (608.2f) for the cause, each into its owner's graveyard unless a replacement effect
// has it put elsewhere (701.9a). Each card the discard makes is marked with the turn, which "if you discarded it this turn" reads (702.187b). It returns what was discarded.
func Cards(g cardDiscarding, cause model.DiscardCause, ids ...model.ObjectID) []model.LeftZone {
	moves := make([]objects.ZoneChange, len(ids))
	for i, id := range ids {
		moves[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}, Discard: cause}
	}
	discarded := g.MoveAll(moves)
	turn := g.Number()
	for _, id := range model.Became(discarded) {
		g.MarkDiscarded(id, turn)
	}
	return discarded
}

// choosingCards is what a player's choosing the cards to discard asks (701.9b).
type choosingCards interface {
	Choose(c choices.Choice) []choices.Option
}

// picking is what picking the cards an instruction has a player discard asks.
type picking interface {
	choosingCards
	Random() *rand.Rand                       // the game's random source
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
	Reveal(ids []model.ObjectID)              // to every player
}

// instruction is what is asked of the spell or ability whose instruction has cards discarded.
type instruction interface {
	You() model.PlayerID // its controller (109.5)
	// Hand returns the cards in the player's hand that match, in a slice of the caller's.
	Hand(p model.PlayerID, f model.ObjectFilter) []model.ObjectID
}

// arranging is what a player's arranging the cards they discarded into their library asks.
type arranging interface {
	choosingCards
	Owner(id model.ObjectID) model.PlayerID
	ArrangeTop(p model.PlayerID, ids []model.ObjectID) // the first one on top
}

// instructedDiscarding is what an instruction to discard asks.
type instructedDiscarding interface {
	picking
	cardDiscarding
	arranging
}

// Instructed has each of the players, in the order given, discard cards of their hand as how says, the spell or ability resolving, instr, having them:
// the cards of each are picked in turn, then all of them are discarded at once (101.4, 608.2f). It returns what was discarded.
func Instructed(g instructedDiscarding, instr instruction, players []model.PlayerID, how model.Discarding, resolving model.ObjectID) []model.LeftZone {
	var ids []model.ObjectID
	for _, p := range players {
		ids = append(ids, pick(g, instr, p, how, resolving)...)
	}
	discarded := Cards(g, model.DiscardCauseEffect, ids...)
	arrange(g, players, discarded, resolving)
	return discarded
}

// arrange has each of the players, in the order given, who had several of their cards discarded into their library at once arrange them (401.4).
// They are on top of it: the one replacement effect that has a discarded card put into a library puts it there (Library of Leng).
func arrange(g arranging, players []model.PlayerID, discarded []model.LeftZone, resolving model.ObjectID) {
	var onTop []model.ObjectID
	for _, l := range discarded {
		if l.To == model.ZoneLibrary {
			onTop = append(onTop, l.Became)
		}
	}
	if len(onTop) < 2 {
		return
	}
	for _, p := range players {
		var theirs []model.ObjectID
		for _, id := range onTop {
			if g.Owner(id) == p {
				theirs = append(theirs, id)
			}
		}
		if len(theirs) < 2 {
			continue
		}
		order := choices.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionPutOnTop}, Options: choosing.ObjectOptions(theirs), Least: len(theirs), Most: len(theirs), Ordered: true}
		for i, o := range g.Choose(order) {
			theirs[i] = o.Object
		}
		g.ArrangeTop(p, theirs)
	}
}

// pick returns the cards of the player's hand that how has them discard: all of those that may be if they are no more than it says (609.3).
// The player reveals their hand, all of it, for another to choose from it (701.20a).
func pick(g picking, instr instruction, p model.PlayerID, how model.Discarding, resolving model.ObjectID) []model.ObjectID {
	if how.YouChoose {
		g.Reveal(g.HandOf(p))
	}
	among := instr.Hand(p, how.Filter)
	switch {
	case how.Hand || how.N >= len(among):
		return among
	case how.N <= 0:
		return nil
	case how.AtRandom:
		g.Random().Shuffle(len(among), func(i, j int) { among[i], among[j] = among[j], among[i] })
		return among[:how.N]
	}
	chooser := p
	if how.YouChoose {
		chooser = instr.You() // in the game, as what resolves is theirs (800.4a)
	}
	return choose(g, chooser, among, how.N, resolving)
}

// choose has the player choose n of the cards to discard (701.9b).
func choose(g choosingCards, p model.PlayerID, among []model.ObjectID, n int, about model.ObjectID) []model.ObjectID {
	discard := choices.Choice{Player: p, Object: about, Purpose: model.Purpose{Action: model.ActionDiscard}, Options: choosing.ObjectOptions(among), Least: n, Most: n}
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
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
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
	Cards(g, model.DiscardCauseHandSize, choose(g, p, g.HandOf(p), held-size.Cards, 0)...)
}
