// Package opening starts the game (103): each player's commanders go to their command zone (103.2c, 903.6) and the rest of their deck, shuffled, becomes their library (103.3),
// then each player draws a hand and takes the mulligans they choose (103.5), then begins with what they may from it (103.6).
// It keeps nothing: the mulligans taken matter only until the opening hands are kept, and the zones are kept by the game's table of objects.
// It reads and writes the state the mechanics share, and asks for what is another's through [Asks].
package opening

import (
	"errors"
	"fmt"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrUnknownCard is returned when a card the game's catalog doesn't hold enters the game, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = errors.New("card not in the catalog")

// Deck is engine.Deck, which documents it.
type Deck struct {
	Commanders []string
	Library    []string
}

// Asks is what starting the game asks of the others.
type Asks interface {
	Format() model.Format
	Lookup(name string) (*cardtext.Entry, bool)                                      // the card of the catalog with the name
	PutCard(c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID // on top of the zone
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
	Draw(p model.PlayerID)                    // the top card of their library (121.1)
	Shuffle(p model.PlayerID)                 // their library
	PutUnderLibrary(ordered []model.ObjectID) // the first one the highest (401.4)
	Choose(c choices.Choice) []choices.Option
}

// startingHandSize is the number of cards a player draws as the game starts, and the size of the hand a mulligan draws (103.5).
const startingHandSize = 7

// PutDeck puts player p's commanders in their command zone (103.2c, 903.6) and the rest of their deck in their library, which it shuffles (103.3).
// It returns an error wrapping [ErrUnknownCard] for a library card the catalog doesn't hold. The caller has checked the commanders.
func PutDeck(w *world.State, g Asks, p model.PlayerID, deck Deck) error {
	for _, name := range deck.Commanders {
		def, _ := g.Lookup(name) // checked with the commanders, which includes that the catalog holds them (ADR 0001)
		g.PutCard(w.Objects.NewCard(def, p, true), model.ZoneCommand, p)
	}
	for _, name := range deck.Library {
		def, ok := g.Lookup(name)
		if !ok {
			return fmt.Errorf("library card %s: %w", name, ErrUnknownCard)
		}
		g.PutCard(w.Objects.NewCard(def, p, false), model.ZoneLibrary, p)
	}
	g.Shuffle(p)
	return nil
}

// DrawHands has each player draw their starting hand and take the mulligans they choose (103.5): each draws seven cards, then in turn order each declares whether they take a mulligan,
// and the players who do take them all at once, shuffling their hand into their library and drawing seven cards again,
// then putting as many cards of their hand on the bottom of their library, in any order, as their mulligans count, so that the next declaration is about the hand they have left.
// That is repeated for the players who took a mulligan, until none does; the hand each player has left is their opening hand.
// The starting player is player 0 (101.4), so turn order is the order of the players.
func DrawHands(w *world.State, g Asks) {
	taken := make([]int, w.Count())
	deciding := make([]model.PlayerID, w.Count())
	for p := range w.Count() {
		deciding[p] = p
		drawHand(g, p)
	}
	for len(deciding) > 0 {
		var mulligan []model.PlayerID
		for _, p := range deciding {
			if mayTakeMulligan(w, p) && declaresMulligan(g, p) {
				mulligan = append(mulligan, p)
			}
		}
		for _, p := range mulligan {
			taken[p]++
			takeMulligan(w, g, p, countedMulligans(w, g, taken[p]))
		}
		deciding = mulligan
	}
}

// mayTakeMulligan reports whether player p may take a mulligan, another one if they took some: they may until their hand is zero cards (103.5).
func mayTakeMulligan(w *world.State, p model.PlayerID) bool {
	return len(w.Objects.Hand(p)) > 0
}

// countedMulligans is how many of the n mulligans a player took, 1 or more, count toward the cards they put on the bottom of their library, and so toward the mulligans they may take:
// the first doesn't in a multiplayer game and in any Brawl game (103.5c, 903.12g).
func countedMulligans(w *world.State, g Asks, n int) int {
	if w.Count() > 2 || g.Format() == model.FormatBrawl {
		return n - 1
	}
	return n
}

// BeginOnBattlefield has each player, in turn order from the starting player (101.4e), begin the game with the cards of their opening hand they choose among those that allow it (103.6, 103.6a),
// put onto the battlefield one at a time, in the order chosen.
// They are there before the first turn, so they entered during none. The starting player, whose turn is the first to begin, has controlled theirs since before it began;
// another player has had no turn, so their creatures are summoning sick until their first (302.6).
func BeginOnBattlefield(w *world.State, g Asks) {
	for p := range w.Count() {
		var allowing []model.ObjectID
		for _, id := range w.Objects.Hand(p) {
			if w.Characteristics(id).Values.MayBeginOnBattlefield {
				allowing = append(allowing, id)
			}
		}
		chosen := g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionBeginOnBattlefield}, Options: choosing.ObjectOptions(allowing), Most: len(allowing)})
		for _, o := range chosen {
			enters := layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p}
			for _, left := range g.MoveAll([]objects.ZoneChange{{ID: o.Object, Enters: enters}}) {
				w.Objects.SetEnteredBeforeTheGame(left.Became)
				if p == w.Turn.Active() {
					w.Objects.SetControlledSinceBeforeTheGame(left.Became)
				}
			}
		}
	}
}

// declaresMulligan asks player p whether they take a mulligan (103.5): choosing nothing is keeping their hand.
func declaresMulligan(g Asks, p model.PlayerID) bool {
	return len(g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionMulligan}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1})) > 0
}

// takeMulligan has player p shuffle their hand into their library, draw a new hand and put n cards of it on the bottom of their library (103.5).
func takeMulligan(w *world.State, g Asks, p model.PlayerID, n int) {
	hand := w.Objects.Hand(p)
	into := make([]objects.ZoneChange, len(hand))
	for i, id := range hand {
		into[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneLibrary}}
	}
	g.MoveAll(into)
	g.Shuffle(p)
	drawHand(g, p)
	putMulligansOnBottom(w, g, p, n)
}

// drawHand has player p draw a hand of seven cards, their starting hand size (103.5).
func drawHand(g Asks, p model.PlayerID) {
	for range startingHandSize {
		g.Draw(p)
	}
}

// putMulligansOnBottom has player p choose n cards of their hand, then the order of them, and put them on the bottom of their library (103.5, 401.4).
func putMulligansOnBottom(w *world.State, g Asks, p model.PlayerID, n int) {
	chosen := g.Choose(choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionChooseToPutOnBottom}, Options: choosing.ObjectOptions(w.Objects.Hand(p)), Least: n, Most: n})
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
