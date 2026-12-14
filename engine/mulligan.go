package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// startingHandSize is the number of cards a player draws as the game starts, and the size of the hand a mulligan draws (103.5).
const startingHandSize = 7

// openingHands has each player draw their starting hand and take the mulligans they choose (103.5): each draws seven cards, then in turn order each declares whether they take a mulligan,
// and the players who do take them all at once, shuffling their hand into their library and drawing seven cards again,
// then putting as many cards of their hand on the bottom of their library, in any order, as their mulligans count, so that the next declaration is about the hand they have left.
// That is repeated for the players who took a mulligan, until none does; the hand each player has left is their opening hand.
// The starting player is player 0 (101.4), so turn order is the order of the players.
func (g *Game) openingHands() {
	taken := make([]int, g.players.Count())
	deciding := make([]PlayerID, g.players.Count())
	for p := range g.players.Count() {
		deciding[p] = p
		g.drawStartingHand(p)
	}
	for len(deciding) > 0 {
		var mulligan []PlayerID
		for _, p := range deciding {
			if g.mayTakeMulligan(taken[p]) && g.declaresMulligan(p) {
				mulligan = append(mulligan, p)
			}
		}
		for _, p := range mulligan {
			taken[p]++
			g.takeMulligan(p, g.countedMulligans(taken[p]))
		}
		deciding = mulligan
	}
}

// countedMulligans is how many of the n mulligans a player took count toward the cards they put on the bottom of their library and the mulligans they may take:
// the first doesn't in a multiplayer game and in any Brawl game (103.5c, 903.12g).
func (g *Game) countedMulligans(n int) int {
	if g.players.Count() > 2 || g.format == FormatBrawl {
		return max(n-1, 0)
	}
	return n
}

// mayTakeMulligan reports whether a player who took n mulligans may take another: their opening hand mustn't be zero cards (103.5).
func (g *Game) mayTakeMulligan(n int) bool {
	return g.countedMulligans(n+1) <= startingHandSize
}

// declaresMulligan asks player p whether they take a mulligan (103.5): choosing nothing is keeping their hand.
func (g *Game) declaresMulligan(p PlayerID) bool {
	return len(g.choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionMulligan}, Options: []Option{{Kind: OptionKindDo}}, Most: 1})) > 0
}

// drawStartingHand has player p draw their starting hand of seven cards (103.5).
func (g *Game) drawStartingHand(p PlayerID) {
	for range startingHandSize {
		g.library.draw((*libraryPort)(g), p)
	}
}

// takeMulligan has player p shuffle their hand into their library, draw a new hand and put n cards of it on the bottom of their library (103.5).
func (g *Game) takeMulligan(p PlayerID, n int) {
	g.batch.begin()
	for _, id := range slices.Clone(g.objects.Hand(p)) {
		g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneLibrary}})
	}
	g.batch.end((*batchPort)(g))
	g.library.shuffle((*libraryPort)(g), p)
	g.drawStartingHand(p)
	g.putMulligansOnBottom(p, n)
}

// putMulligansOnBottom has player p choose n cards of their hand, then the order of them, and put them on the bottom of their library (103.5, 401.4).
func (g *Game) putMulligansOnBottom(p PlayerID, n int) {
	n = min(n, len(g.objects.Hand(p)))
	if n == 0 {
		return
	}
	chosen := g.choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionChooseToPutOnBottom}, Options: choosing.ObjectOptions(g.objects.Hand(p)), Least: n, Most: n})
	cards := make([]ObjectID, len(chosen))
	for i, o := range chosen {
		cards[i] = o.Object
	}
	ordered := g.choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionPutOnBottom}, Options: choosing.ObjectOptions(cards), Least: n, Most: n, Ordered: true})
	for i, o := range ordered {
		cards[i] = o.Object
	}
	g.library.putInOrder((*libraryPort)(g), cards, true)
}
