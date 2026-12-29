// Package opening starts the game (103): each player's commanders go to their command zone (103.2c, 903.6) and the rest of their deck, shuffled, becomes their library (103.3),
// then each player draws a hand and takes the mulligans they choose (103.5).
// It keeps nothing: the mulligans taken matter only until the opening hands are kept, and the zones are kept by the game's table of objects.
// It asks the game for each thing that is another's, through the interfaces it declares.
package opening

import (
	"errors"
	"fmt"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrUnknownCard is returned when a card the game's catalog doesn't hold enters the game, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = errors.New("card not in the catalog")

// Deck is a player's deck as the game starts (100.2): their commanders and the cards that become their library (103.3).
type Deck struct {
	// Commanders names the player's commander, or two when a partner ability allows it (702.124a), which start in their command zone (903.6); none for a game without commanders (903.4f).
	Commanders []string
	// Library names the cards of the player's library, which is shuffled as the game starts (103.3).
	Library []string
}

// deckPutting is what putting a deck in its zones asks (103.2c, 103.3).
type deckPutting interface {
	Lookup(name string) (*cardtext.Entry, bool) // the card of the catalog with the name
	NewCard(def *cardtext.Entry, owner model.PlayerID, commander bool) model.CardID
	PutCard(c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID // on top of the zone
	Shuffle(p model.PlayerID)                                                        // their library
}

// mulliganCounting is what telling which mulligans count asks (103.5c, 903.12g).
type mulliganCounting interface {
	Count() model.PlayerID // how many players the game has
	Format() model.Format
}

// handDrawing is what drawing a hand asks (103.5).
type handDrawing interface {
	Draw(p model.PlayerID) // the top card of their library (121.1)
}

// mulliganTaking is what taking a mulligan asks (103.5).
type mulliganTaking interface {
	handDrawing
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
	Shuffle(p model.PlayerID) // their library
	Choose(c choices.Choice) []choices.Option
	PutUnderLibrary(ordered []model.ObjectID) // the first one the highest (401.4)
}

// handsOpening is what coming to the opening hands asks (103.5).
type handsOpening interface {
	mulliganCounting
	mulliganTaking
}

// startingHandSize is the number of cards a player draws as the game starts, and the size of the hand a mulligan draws (103.5).
const startingHandSize = 7

// PutDeck puts player p's commanders in their command zone (103.2c, 903.6) and the rest of their deck in their library, which it shuffles (103.3).
// It returns an error wrapping [ErrUnknownCard] for a library card the catalog doesn't hold. The caller has checked the commanders.
func PutDeck(g deckPutting, p model.PlayerID, deck Deck) error {
	for _, name := range deck.Commanders {
		def, _ := g.Lookup(name) // checked with the commanders, which includes that the catalog holds them (ADR 0001)
		g.PutCard(g.NewCard(def, p, true), model.ZoneCommand, p)
	}
	for _, name := range deck.Library {
		def, ok := g.Lookup(name)
		if !ok {
			return fmt.Errorf("library card %s: %w", name, ErrUnknownCard)
		}
		g.PutCard(g.NewCard(def, p, false), model.ZoneLibrary, p)
	}
	g.Shuffle(p)
	return nil
}

// DrawHands has each player draw their starting hand and take the mulligans they choose (103.5): each draws seven cards, then in turn order each declares whether they take a mulligan,
// and the players who do take them all at once, shuffling their hand into their library and drawing seven cards again,
// then putting as many cards of their hand on the bottom of their library, in any order, as their mulligans count, so that the next declaration is about the hand they have left.
// That is repeated for the players who took a mulligan, until none does; the hand each player has left is their opening hand.
// The starting player is player 0 (101.4), so turn order is the order of the players.
func DrawHands(g handsOpening) {
	taken := make([]int, g.Count())
	deciding := make([]model.PlayerID, g.Count())
	for p := range g.Count() {
		deciding[p] = p
		drawHand(g, p)
	}
	for len(deciding) > 0 {
		var mulligan []model.PlayerID
		for _, p := range deciding {
			if mayTakeMulligan(g, p) && declaresMulligan(g, p) {
				mulligan = append(mulligan, p)
			}
		}
		for _, p := range mulligan {
			taken[p]++
			takeMulligan(g, p, countedMulligans(g, taken[p]))
		}
		deciding = mulligan
	}
}

// mayTakeMulligan reports whether player p may take a mulligan, another one if they took some: they may until their hand is zero cards (103.5).
func mayTakeMulligan(g mulliganTaking, p model.PlayerID) bool {
	return len(g.HandOf(p)) > 0
}

// countedMulligans is how many of the n mulligans a player took, 1 or more, count toward the cards they put on the bottom of their library, and so toward the mulligans they may take:
// the first doesn't in a multiplayer game and in any Brawl game (103.5c, 903.12g).
func countedMulligans(g mulliganCounting, n int) int {
	if g.Count() > 2 || g.Format() == model.FormatBrawl {
		return n - 1
	}
	return n
}

// declaresMulligan asks player p whether they take a mulligan (103.5): choosing nothing is keeping their hand.
func declaresMulligan(g mulliganTaking, p model.PlayerID) bool {
	return len(g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionMulligan}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1})) > 0
}

// takeMulligan has player p shuffle their hand into their library, draw a new hand and put n cards of it on the bottom of their library (103.5).
func takeMulligan(g mulliganTaking, p model.PlayerID, n int) {
	hand := g.HandOf(p)
	into := make([]objects.ZoneChange, len(hand))
	for i, id := range hand {
		into[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}}
	}
	g.MoveAll(into)
	g.Shuffle(p)
	drawHand(g, p)
	putMulligansOnBottom(g, p, n)
}

// drawHand has player p draw a hand of seven cards, their starting hand size (103.5).
func drawHand(g handDrawing, p model.PlayerID) {
	for range startingHandSize {
		g.Draw(p)
	}
}

// putMulligansOnBottom has player p choose n cards of their hand, then the order of them, and put them on the bottom of their library (103.5, 401.4).
func putMulligansOnBottom(g mulliganTaking, p model.PlayerID, n int) {
	chosen := g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionChooseToPutOnBottom}, Options: choosing.ObjectOptions(g.HandOf(p)), Least: n, Most: n})
	cards := make([]model.ObjectID, len(chosen))
	for i, o := range chosen {
		cards[i] = o.Object
	}
	ordered := g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionPutOnBottom}, Options: choosing.ObjectOptions(cards), Least: n, Most: n, Ordered: true})
	for i, o := range ordered {
		cards[i] = o.Object
	}
	g.PutUnderLibrary(cards)
}
