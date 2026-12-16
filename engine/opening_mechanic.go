package engine

import (
	"fmt"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The game starts (103): each player's commanders go to their command zone (103.2c, 903.6) and the rest of their deck, shuffled, becomes their library (103.3),
// then each player draws a hand and takes the mulligans they choose (103.5).
// The mechanic keeps nothing: the mulligans taken matter only until the opening hands are kept, and the zones are the objects'.
// It asks the game for each thing that is another's, through the interfaces below.

// deckPutting is what putting a deck in its zones asks (103.2c, 103.3).
type deckPutting interface {
	Lookup(name string) (*cardtext.Entry, bool) // the card of the catalog with the name
	NewCard(def *cardtext.Entry, owner PlayerID, commander bool) CardID
	PutCard(c CardID, to zone, controller PlayerID) ObjectID // on top of the zone
	Shuffle(p PlayerID)                                      // their library
}

// mulliganCounting is what telling which mulligans count asks (103.5c, 903.12g).
type mulliganCounting interface {
	Count() PlayerID // how many players the game has
	Format() Format
}

// handDrawing is what drawing a hand asks (103.5).
type handDrawing interface {
	Draw(p PlayerID) // the top card of their library (121.1)
}

// mulliganTaking is what taking a mulligan asks (103.5).
type mulliganTaking interface {
	handDrawing
	HandOf(p PlayerID) []ObjectID // not to be kept
	MoveAll(ms []objects.ZoneMove) []model.LeftZone
	Shuffle(p PlayerID) // their library
	Choose(c Choice) []Option
	PutUnderLibrary(ordered []ObjectID) // the first one the highest (401.4)
}

// handsOpening is what coming to the opening hands asks (103.5).
type handsOpening interface {
	mulliganCounting
	mulliganTaking
}

// opening is the start of the game, up to the opening hands.
type opening struct{}

// startingHandSize is the number of cards a player draws as the game starts, and the size of the hand a mulligan draws (103.5).
const startingHandSize = 7

// putDeck puts player p's commanders in their command zone (103.2c, 903.6) and the rest of their deck in their library, which it shuffles (103.3).
// It returns an error wrapping [ErrUnknownCard] for a library card the catalog doesn't hold. The commanders have been checked ([CheckCommanders]).
func (opening) putDeck(g deckPutting, p PlayerID, deck Deck) error {
	for _, name := range deck.Commanders {
		def, _ := g.Lookup(name) // checked with the commanders, which includes that the catalog holds them (ADR 0001)
		g.PutCard(g.NewCard(def, p, true), zoneCommand, p)
	}
	for _, name := range deck.Library {
		def, ok := g.Lookup(name)
		if !ok {
			return fmt.Errorf("library card %s: %w", name, ErrUnknownCard)
		}
		g.PutCard(g.NewCard(def, p, false), zoneLibrary, p)
	}
	g.Shuffle(p)
	return nil
}

// drawOpeningHands has each player draw their starting hand and take the mulligans they choose (103.5): each draws seven cards, then in turn order each declares whether they take a mulligan,
// and the players who do take them all at once, shuffling their hand into their library and drawing seven cards again,
// then putting as many cards of their hand on the bottom of their library, in any order, as their mulligans count, so that the next declaration is about the hand they have left.
// That is repeated for the players who took a mulligan, until none does; the hand each player has left is their opening hand.
// The starting player is player 0 (101.4), so turn order is the order of the players.
func (o opening) drawOpeningHands(g handsOpening) {
	taken := make([]int, g.Count())
	deciding := make([]PlayerID, g.Count())
	for p := range g.Count() {
		deciding[p] = p
		o.drawHand(g, p)
	}
	for len(deciding) > 0 {
		var mulligan []PlayerID
		for _, p := range deciding {
			if o.mayTakeMulligan(g, taken[p]) && o.declaresMulligan(g, p) {
				mulligan = append(mulligan, p)
			}
		}
		for _, p := range mulligan {
			taken[p]++
			o.takeMulligan(g, p, o.countedMulligans(g, taken[p]))
		}
		deciding = mulligan
	}
}

// mayTakeMulligan reports whether a player who took n mulligans may take another: their opening hand mustn't be zero cards (103.5).
func (o opening) mayTakeMulligan(g mulliganCounting, n int) bool {
	return o.countedMulligans(g, n+1) <= startingHandSize
}

// countedMulligans is how many of the n mulligans a player took, 1 or more, count toward the cards they put on the bottom of their library and the mulligans they may take:
// the first doesn't in a multiplayer game and in any Brawl game (103.5c, 903.12g).
func (opening) countedMulligans(g mulliganCounting, n int) int {
	if g.Count() > 2 || g.Format() == FormatBrawl {
		return n - 1
	}
	return n
}

// declaresMulligan asks player p whether they take a mulligan (103.5): choosing nothing is keeping their hand.
func (opening) declaresMulligan(g mulliganTaking, p PlayerID) bool {
	return len(g.Choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionMulligan}, Options: []Option{{Kind: OptionKindDo}}, Most: 1})) > 0
}

// takeMulligan has player p shuffle their hand into their library, draw a new hand and put n cards of it on the bottom of their library (103.5).
func (o opening) takeMulligan(g mulliganTaking, p PlayerID, n int) {
	hand := g.HandOf(p)
	into := make([]objects.ZoneMove, len(hand))
	for i, id := range hand {
		into[i] = objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneLibrary}}
	}
	g.MoveAll(into)
	g.Shuffle(p)
	o.drawHand(g, p)
	o.putMulligansOnBottom(g, p, n)
}

// drawHand has player p draw a hand of seven cards, their starting hand size (103.5).
func (opening) drawHand(g handDrawing, p PlayerID) {
	for range startingHandSize {
		g.Draw(p)
	}
}

// putMulligansOnBottom has player p choose n cards of their hand, or all of a smaller one, then the order of them, and put them on the bottom of their library (103.5, 401.4).
func (opening) putMulligansOnBottom(g mulliganTaking, p PlayerID, n int) {
	n = min(n, len(g.HandOf(p)))
	chosen := g.Choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionChooseToPutOnBottom}, Options: choosing.ObjectOptions(g.HandOf(p)), Least: n, Most: n})
	cards := make([]ObjectID, len(chosen))
	for i, o := range chosen {
		cards[i] = o.Object
	}
	ordered := g.Choose(Choice{Player: p, Purpose: model.Purpose{Action: model.ActionPutOnBottom}, Options: choosing.ObjectOptions(cards), Least: n, Most: n, Ordered: true})
	for i, o := range ordered {
		cards[i] = o.Object
	}
	g.PutUnderLibrary(cards)
}
