package engine_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// openingLibrary is the size of the libraries of the games of these tests, large enough to draw several hands.
const openingLibrary = 40

// distinctCards returns the names of as many different cards as the libraries of these tests hold, so that a card can be told from the others by its name.
func distinctCards() []string {
	var names []string
	for _, c := range cards.All() {
		if front := c.Front(); !front.Supertypes.Has(engine.SupertypeLegendary) && len(names) < openingLibrary {
			names = append(names, front.Name)
		}
	}
	return names
}

// openingGame is a game as it starts, with the choices of its opening hands recorded.
type openingGame struct {
	*engine.Game

	mulligans []engine.PlayerID         // the players asked whether to take a mulligan, in order
	bottoms   []engine.Choice           // the choices of the cards to put on the bottom of a library
	handsThen [][]engine.ObjectID       // the hand of the player of each of those choices as it was asked
	handSizes map[engine.PlayerID][]int // the size of each player's hand each time they were asked whether to take a mulligan
	chosen    [][]string                // the names of the cards each of those choices puts on the bottom
}

// newOpeningGame starts a game of the format with n players, each with a library of 40 cards, in which player p takes want[p] mulligans,
// and puts the first cards offered on the bottom of their library.
func newOpeningGame(t *testing.T, format engine.Format, n int, want map[engine.PlayerID]int) *openingGame {
	t.Helper()

	cfg := formatConfig(format, n)
	for p := range cfg.Players {
		cfg.Players[p].Library = distinctCards()
	}
	og := &openingGame{handSizes: map[engine.PlayerID][]int{}}
	taken := map[engine.PlayerID]int{}
	cfg.Chooser = picker{pick: func(g *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionMulligan {
			og.mulligans = append(og.mulligans, c.Player)
			og.handSizes[c.Player] = append(og.handSizes[c.Player], len(g.Hand(c.Player)))
			taken[c.Player]++
			if taken[c.Player] <= want[c.Player] {
				return []int{0}
			}
			return []int{}
		}
		if c.Purpose.Action == model.ActionChooseToPutOnBottom {
			og.bottoms = append(og.bottoms, c)
			og.handsThen = append(og.handsThen, g.Hand(c.Player))
			chosen := make([]int, c.Most)
			var names []string
			for i := range chosen {
				chosen[i] = i
				names = append(names, g.Name(c.Options[i].Object))
			}
			og.chosen = append(og.chosen, names)
			return chosen
		}
		return nil
	}}
	cfg.Seed = 7
	og.Game = mustNewGameWithOpeningHands(t, cfg)
	return og
}

// checkHands checks the size of the hand of each player, and that the rest of their cards are in their library.
func (og *openingGame) checkHands(t *testing.T, hands ...int) {
	t.Helper()

	for p, want := range hands {
		if got := len(og.Hand(engine.PlayerID(p))); got != want {
			t.Errorf("len(Hand(%d)) = %d, want %d", p, got, want)
		}
		if got, want := og.LibrarySize(engine.PlayerID(p)), openingLibrary-want; got != want {
			t.Errorf("LibrarySize(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule103_5_EachPlayerDrawsASevenCardHandAndIsAskedToKeepIt checks 103.5: each player draws seven cards, then the starting player declares whether they take a mulligan, then each other player in turn order;
// a player who keeps is asked no more.
func TestRule103_5_EachPlayerDrawsASevenCardHandAndIsAskedToKeepIt(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, engine.FormatNoCommander, 3, nil)

	og.checkHands(t, 7, 7, 7)
	if want := []engine.PlayerID{0, 1, 2}; !slices.Equal(og.mulligans, want) {
		t.Errorf("players asked whether to take a mulligan = %v, want %v", og.mulligans, want)
	}
	if len(og.bottoms) != 0 {
		t.Errorf("choices of cards to put on the bottom = %d, want none: nobody took a mulligan", len(og.bottoms))
	}
}

// TestRule103_5_ALondonMulliganPutsACardOnTheBottomOfTheLibrary checks 103.5: in a two-player game the first mulligan counts; a player other than the first takes it, once each player has declared,
// draws seven cards again and puts one of them on the bottom of their library, which they choose from their own hand.
func TestRule103_5_ALondonMulliganPutsACardOnTheBottomOfTheLibrary(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, engine.FormatNoCommander, 2, map[engine.PlayerID]int{1: 1})

	og.checkHands(t, 7, 6)
	if want := []engine.PlayerID{0, 1, 1}; !slices.Equal(og.mulligans, want) {
		t.Errorf("players asked whether to take a mulligan = %v, want %v: player 0 keeps, player 1 takes one and is asked again", og.mulligans, want)
	}
	if len(og.bottoms) != 1 {
		t.Fatalf("choices of cards to put on the bottom = %d, want 1", len(og.bottoms))
	}
	c, hand := og.bottoms[0], og.handsThen[0]
	if c.Player != 1 || c.Least != 1 || c.Most != 1 || len(c.Options) != 7 {
		t.Errorf("choice of the card to put on the bottom = player %d's, %d to %d of %d options, want player 1's, 1 to 1 of 7", c.Player, c.Least, c.Most, len(c.Options))
	}
	for _, o := range c.Options {
		if !slices.Contains(hand, o.Object) {
			t.Errorf("option %+v of the card to put on the bottom isn't a card of player 1's hand, %v", o, hand)
		}
	}
	if got, want := og.Name(engine.Library(og.Game, 1)[0]), og.chosen[0][0]; got != want {
		t.Errorf("bottom card of player 1's library = %s, want the one chosen, %s", got, want)
	}
	if got := names(og.Game, og.Hand(1)); slices.Contains(got, og.chosen[0][0]) {
		t.Errorf("Hand(1) = %q, still holds the card put on the bottom, %s", got, og.chosen[0][0])
	}
}

// TestRule103_5c_TheFirstMulliganIsFree checks 103.5c, 903.12g: in a multiplayer game and in any Brawl game the first mulligan a player takes puts no card on the bottom of their library,
// and each other one puts one.
func TestRule103_5c_TheFirstMulliganIsFree(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		format      engine.Format
		players     int
		mulligans   int
		wantHand    int
		wantBottoms int // the choices of the cards to put on the bottom
	}{
		{"multiplayer_one", engine.FormatNoCommander, 3, 1, 7, 0},
		{"multiplayer_two", engine.FormatNoCommander, 3, 2, 6, 1},
		{"multiplayer_three", engine.FormatNoCommander, 4, 3, 5, 2},
		{"multiplayer_commander_one", engine.FormatCommander, 4, 1, 7, 0},
		{"two_player_brawl_one", engine.FormatBrawl, 2, 1, 7, 0},
		{"two_player_brawl_two", engine.FormatBrawl, 2, 2, 6, 1},
		{"multiplayer_brawl_one", engine.FormatBrawl, 4, 1, 7, 0},
		{"two_player_commander_one", engine.FormatCommander, 2, 1, 6, 1},
		{"two_player_one", engine.FormatNoCommander, 2, 1, 6, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			og := newOpeningGame(t, test.format, test.players, map[engine.PlayerID]int{1: test.mulligans})

			hands := slices.Repeat([]int{7}, test.players)
			hands[1] = test.wantHand
			og.checkHands(t, hands...)
			if got := len(og.bottoms); got != test.wantBottoms {
				t.Errorf("choices of cards to put on the bottom = %d, want %d", got, test.wantBottoms)
			}
			if got := len(slices.DeleteFunc(slices.Clone(og.mulligans), func(p engine.PlayerID) bool { return p != 1 })); got != test.mulligans+1 {
				t.Errorf("times player 1 was asked whether to take a mulligan = %d, want %d", got, test.mulligans+1)
			}
		})
	}
}

// TestRule103_5_ThePlayersWhoTookMulligansEachPutTheirOwnCardsOnTheBottom checks 103.5: several players take mulligans, each declaring in turn order,
// and each puts the cards on the bottom of their own library, chosen from their own hand.
func TestRule103_5_ThePlayersWhoTookMulligansEachPutTheirOwnCardsOnTheBottom(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, engine.FormatNoCommander, 3, map[engine.PlayerID]int{0: 2, 2: 3})

	og.checkHands(t, 6, 7, 5)
	if want := []engine.PlayerID{0, 1, 2, 0, 2, 0, 2, 2}; !slices.Equal(og.mulligans, want) {
		t.Errorf("players asked whether to take a mulligan = %v, want %v", og.mulligans, want)
	}
	var owners []engine.PlayerID
	for _, c := range og.bottoms {
		owners = append(owners, c.Player)
	}
	if want := []engine.PlayerID{0, 2, 2}; !slices.Equal(owners, want) {
		t.Errorf("players who chose cards to put on the bottom = %v, want %v: after each mulligan that counts, in turn order", owners, want)
	}
	if got, want := []int{og.bottoms[0].Most, og.bottoms[1].Most, og.bottoms[2].Most}, []int{1, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("cards chosen to put on the bottom each time = %v, want %v", got, want)
	}
	for i, c := range og.bottoms {
		for _, o := range c.Options {
			if !slices.Contains(og.handsThen[i], o.Object) {
				t.Errorf("option %+v of player %d's cards to put on the bottom isn't one of their hand", o, c.Player)
			}
		}
	}
}

// TestRule103_5_TheNextDeclarationIsMadeOnTheReducedHand checks 103.5: a player puts the cards on the bottom as they take a mulligan, so they declare again with the hand they have left.
func TestRule103_5_TheNextDeclarationIsMadeOnTheReducedHand(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, engine.FormatNoCommander, 2, map[engine.PlayerID]int{1: 3})

	if got, want := og.handSizes[1], []int{7, 6, 5, 4}; !slices.Equal(got, want) {
		t.Errorf("sizes of player 1's hand as they were asked whether to take a mulligan = %v, want %v", got, want)
	}
	if got, want := og.handSizes[0], []int{7}; !slices.Equal(got, want) {
		t.Errorf("sizes of player 0's hand as they were asked whether to take a mulligan = %v, want %v: a player who keeps isn't asked again", got, want)
	}
}

// TestRule103_5_APlayerTakesMulligansUntilTheirHandWouldBeEmpty checks 103.5, 103.5c: a player who takes a mulligan every time is asked until their opening hand would be zero cards:
// seven mulligans count in a two-player game, and eight are taken where the first is free.
func TestRule103_5_APlayerTakesMulligansUntilTheirHandWouldBeEmpty(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		format  engine.Format
		players int
		want    int // how many times player 1 is asked
	}{
		{engine.FormatNoCommander, 2, 7},
		{engine.FormatBrawl, 2, 8},
		{engine.FormatNoCommander, 3, 8},
	} {
		t.Run(fmt.Sprintf("format_%d_players_%d", test.format, test.players), func(t *testing.T) {
			t.Parallel()

			og := newOpeningGame(t, test.format, test.players, map[engine.PlayerID]int{1: 100})

			got := len(slices.DeleteFunc(slices.Clone(og.mulligans), func(p engine.PlayerID) bool { return p != 1 }))
			if got != test.want {
				t.Errorf("times player 1 was asked whether to take a mulligan = %d, want %d", got, test.want)
			}
			if got := len(og.Hand(1)); got != 0 {
				t.Errorf("len(Hand(1)) = %d, want 0", got)
			}
		})
	}
}

// TestOpeningHandChoicesAreWaitedForAndCloned checks that a game that waits for the declarations of mulligans and the cards to put on the bottom, rather than have them made at once,
// comes to what making them at once does, and so does a clone made as it waits, given the same answer; another answer has it come to something else.
// Issue 40 decided that the declaration is asked through the Chooser like every other choice, and issue 53 that every choice is waited for.
func TestOpeningHandChoicesAreWaitedForAndCloned(t *testing.T) {
	t.Parallel()

	atOnce := newOpeningGame(t, engine.FormatNoCommander, 2, map[engine.PlayerID]int{1: 1})
	cfg := formatConfig(engine.FormatNoCommander, 2)
	for p := range cfg.Players {
		cfg.Players[p].Library = distinctCards()
	}
	cfg.Chooser, cfg.Seed = waiter{}, 7
	g := mustNewGameWithOpeningHands(t, cfg)

	for _, step := range []struct {
		player engine.PlayerID
		action model.Action
		answer []int
		other  []int // another answer, if there is one
		same   bool  // whether the other answer comes to the same game for now, the declarations of a round being made before any mulligan is taken
	}{
		{0, model.ActionMulligan, []int{}, []int{0}, true},
		{1, model.ActionMulligan, []int{0}, []int{}, false},
		{1, model.ActionChooseToPutOnBottom, []int{0}, []int{1}, false},
		{1, model.ActionMulligan, []int{}, []int{0}, false},
	} {
		c, ok := g.Waiting()
		if !ok || c.Player != step.player || c.Purpose.Action != step.action {
			t.Fatalf("Waiting() = %+v, %t, want player %d's choice for %v", c, ok, step.player, step.action)
		}
		clone, other := g.Clone(), g.Clone()
		mustAnswer(t, g, step.answer...)
		mustAnswer(t, clone, step.answer...)
		mustAnswer(t, other, step.other...)

		if got, want := summary(clone), summary(g); got != want {
			t.Errorf("clone came to\n%s, want\n%s", got, want)
		}
		if got, notWant := summary(other), summary(g); got == notWant && !step.same {
			t.Errorf("another answer to player %d's choice for %v came to the same game as the first:\n%s", step.player, step.action, got)
		}
	}

	if c, ok := g.Waiting(); ok {
		t.Fatalf("Waiting() = %+v after the last answer, want none", c)
	}
	if got, want := summary(g), summary(atOnce.Game); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s, as when the choices are made at once", got, want)
	}
}
