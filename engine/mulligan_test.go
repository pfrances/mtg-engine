package engine_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule103_5_EachPlayerDrawsASevenCardHandAndIsAskedToKeepIt checks 103.5: each player draws seven cards, then the starting player declares whether they take a mulligan, then each other player in turn order;
// a player who keeps is asked no more.
func TestRule103_5_EachPlayerDrawsASevenCardHandAndIsAskedToKeepIt(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, model.FormatNoCommander, 3, nil)

	if got, want := og.sizes(), sizesOf(7, 7, 7); !slices.Equal(got, want) {
		t.Errorf("sizes of the hands and libraries = %v, want %v", got, want)
	}
	if want := []model.PlayerID{0, 1, 2}; !slices.Equal(og.mulligans, want) {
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

	og := newOpeningGame(t, model.FormatNoCommander, 2, map[model.PlayerID]int{1: 1})

	if got, want := og.sizes(), sizesOf(7, 6); !slices.Equal(got, want) {
		t.Errorf("sizes of the hands and libraries = %v, want %v", got, want)
	}
	if want := []model.PlayerID{0, 1, 1}; !slices.Equal(og.mulligans, want) {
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
	if got, want := og.Name(og.Library(1)[0]), og.chosen[0][0]; got != want {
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

	tests := []struct {
		name        string
		format      model.Format
		players     int
		mulligans   int
		wantHand    int
		wantBottoms int // the choices of the cards to put on the bottom
	}{
		{name: "multiplayer_one", format: model.FormatNoCommander, players: 3, mulligans: 1, wantHand: 7, wantBottoms: 0},
		{name: "multiplayer_two", format: model.FormatNoCommander, players: 3, mulligans: 2, wantHand: 6, wantBottoms: 1},
		{name: "multiplayer_three", format: model.FormatNoCommander, players: 4, mulligans: 3, wantHand: 5, wantBottoms: 2},
		{name: "multiplayer_commander_one", format: model.FormatCommander, players: 4, mulligans: 1, wantHand: 7, wantBottoms: 0},
		{name: "two_player_brawl_one", format: model.FormatBrawl, players: 2, mulligans: 1, wantHand: 7, wantBottoms: 0},
		{name: "two_player_brawl_two", format: model.FormatBrawl, players: 2, mulligans: 2, wantHand: 6, wantBottoms: 1},
		{name: "multiplayer_brawl_one", format: model.FormatBrawl, players: 4, mulligans: 1, wantHand: 7, wantBottoms: 0},
		{name: "two_player_commander_one", format: model.FormatCommander, players: 2, mulligans: 1, wantHand: 6, wantBottoms: 1},
		{name: "two_player_one", format: model.FormatNoCommander, players: 2, mulligans: 1, wantHand: 6, wantBottoms: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			og := newOpeningGame(t, tc.format, tc.players, map[model.PlayerID]int{1: tc.mulligans})

			hands := slices.Repeat([]int{7}, tc.players)
			hands[1] = tc.wantHand
			if got, want := og.sizes(), sizesOf(hands...); !slices.Equal(got, want) {
				t.Errorf("sizes of the hands and libraries = %v, want %v", got, want)
			}
			if got := len(og.bottoms); got != tc.wantBottoms {
				t.Errorf("choices of cards to put on the bottom = %d, want %d", got, tc.wantBottoms)
			}
			if got := og.timesAsked(1); got != tc.mulligans+1 {
				t.Errorf("times player 1 was asked whether to take a mulligan = %d, want %d", got, tc.mulligans+1)
			}
		})
	}
}

// TestRule103_5_ThePlayersWhoTookMulligansEachPutTheirOwnCardsOnTheBottom checks 103.5: several players take mulligans, each declaring in turn order,
// and each puts the cards on the bottom of their own library, chosen from their own hand.
func TestRule103_5_ThePlayersWhoTookMulligansEachPutTheirOwnCardsOnTheBottom(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, model.FormatNoCommander, 3, map[model.PlayerID]int{0: 2, 2: 3})

	if got, want := og.sizes(), sizesOf(6, 7, 5); !slices.Equal(got, want) {
		t.Errorf("sizes of the hands and libraries = %v, want %v", got, want)
	}
	if want := []model.PlayerID{0, 1, 2, 0, 2, 0, 2, 2}; !slices.Equal(og.mulligans, want) {
		t.Errorf("players asked whether to take a mulligan = %v, want %v", og.mulligans, want)
	}
	var owners []model.PlayerID
	for _, c := range og.bottoms {
		owners = append(owners, c.Player)
	}
	if want := []model.PlayerID{0, 2, 2}; !slices.Equal(owners, want) {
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

// TestRule103_5_MulligansAreTakenOnceEachPlayerHasDeclared checks 103.5: player 0 declares that they take a mulligan, and still has the hand they declared it about as player 1 declares;
// they take it after that, so they declare again about a new hand.
func TestRule103_5_MulligansAreTakenOnceEachPlayerHasDeclared(t *testing.T) {
	t.Parallel()

	var hands [][]model.ObjectID // player 0's, at each declaration
	cfg, decks := formatConfig(model.FormatNoCommander, 2)
	for p := range decks {
		decks[p].Library = distinctCards()
	}
	cfg.Chooser = picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionMulligan {
			return nil
		}
		hands = append(hands, engine.Referee(v).Hand(0))
		if len(hands) == 1 {
			return []int{0}
		}
		return []int{}
	}}
	mustNewGameWithOpeningHands(t, cfg, decks)

	if len(hands) != 3 {
		t.Fatalf("declarations = %d, want 3: player 0's, player 1's and player 0's again", len(hands))
	}
	if !slices.Equal(hands[1], hands[0]) {
		t.Errorf("player 0's hand as player 1 declares = %v, want the one they declared a mulligan about, %v", hands[1], hands[0])
	}
	if slices.ContainsFunc(hands[2], func(id model.ObjectID) bool { return slices.Contains(hands[0], id) }) {
		t.Errorf("player 0's hand as they declare again = %v, want none of the objects of the hand they put into their library, %v", hands[2], hands[0])
	}
}

// TestRule103_5_TheNextDeclarationIsMadeOnTheReducedHand checks 103.5: a player puts the cards on the bottom as they take a mulligan, so they declare again with the hand they have left.
func TestRule103_5_TheNextDeclarationIsMadeOnTheReducedHand(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, model.FormatNoCommander, 2, map[model.PlayerID]int{1: 3})

	if got, want := og.handSizesAsked(1), []int{7, 6, 5, 4}; !slices.Equal(got, want) {
		t.Errorf("sizes of player 1's hand as they were asked whether to take a mulligan = %v, want %v", got, want)
	}
	if got, want := og.handSizesAsked(0), []int{7}; !slices.Equal(got, want) {
		t.Errorf("sizes of player 0's hand as they were asked whether to take a mulligan = %v, want %v: a player who keeps isn't asked again", got, want)
	}
}

// TestRule103_5_APlayerTakesMulligansUntilTheirHandWouldBeEmpty checks 103.5, 103.5c: a player who takes a mulligan every time is asked until their opening hand would be zero cards:
// seven mulligans count in a two-player game, and eight are taken where the first is free.
func TestRule103_5_APlayerTakesMulligansUntilTheirHandWouldBeEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format  model.Format
		players int
		want    int // how many times player 1 is asked
	}{
		{format: model.FormatNoCommander, players: 2, want: 7},
		{format: model.FormatBrawl, players: 2, want: 8},
		{format: model.FormatNoCommander, players: 3, want: 8},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("format_%d_players_%d", tc.format, tc.players), func(t *testing.T) {
			t.Parallel()

			og := newOpeningGame(t, tc.format, tc.players, map[model.PlayerID]int{1: 100})

			got := og.timesAsked(1)
			if got != tc.want {
				t.Errorf("times player 1 was asked whether to take a mulligan = %d, want %d", got, tc.want)
			}
			if got := len(og.Hand(1)); got != 0 {
				t.Errorf("len(Hand(1)) = %d, want 0", got)
			}
		})
	}
}

// TestRule103_5_APlayerWhoseHandIsEmptyTakesNoFurtherMulligan checks 103.5: player 1, whose library holds fewer cards than a hand, takes every mulligan they may,
// and isn't asked for another once their hand holds no card, whether their first mulligan is free (103.5c) or not.
func TestRule103_5_APlayerWhoseHandIsEmptyTakesNoFurtherMulligan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		players int
		library int
		want    []int // the sizes of player 1's hand as they are asked
	}{
		{name: "two_players_three_cards", players: 2, library: 3, want: []int{3, 2, 1}},
		{name: "two_players_six_cards", players: 2, library: 6, want: []int{6, 5, 4, 3, 2, 1}},
		{name: "two_players_no_card", players: 2, library: 0},
		{name: "three_players_three_cards", players: 3, library: 3, want: []int{3, 3, 2, 1}},
		{name: "three_players_no_card", players: 3, library: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			libraries := slices.Repeat([][]string{distinctCards()}, tc.players)
			libraries[1] = libraries[1][:tc.library]
			og := newOpeningGameOf(t, model.FormatNoCommander, libraries, map[model.PlayerID]int{1: 100})

			if got := og.handSizesAsked(1); !slices.Equal(got, tc.want) {
				t.Errorf("sizes of player 1's hand as they were asked whether to take a mulligan = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule103_5_ThePlayerWhoTookMulligansOrdersTheCardsOnTheBottom checks 103.5, 401.4: in a three-player game a player who takes three mulligans puts two cards on the bottom of their library,
// choosing them from their own hand and then their order, and the order they chose is that of the bottom of their library.
func TestRule103_5_ThePlayerWhoTookMulligansOrdersTheCardsOnTheBottom(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, model.FormatNoCommander, 3, map[model.PlayerID]int{2: 3})

	if len(og.orderings) != 1 || len(og.chosen) != 2 {
		t.Fatalf("choices of the order of the cards to put on the bottom = %d, and of the cards to put there = %d, want 1 and 2: a single card has no order to choose", len(og.orderings), len(og.chosen))
	}
	c, chosen, ordered := og.orderings[0], og.chosen[1], og.ordered[0]
	if c.Player != 2 || !c.Ordered || c.Least != 2 || c.Most != 2 || len(c.Options) != 2 {
		t.Errorf("choice of the order of the cards to put on the bottom = player %d's, ordered %t, %d to %d of %d options, want player 2's, ordered, 2 to 2 of 2",
			c.Player, c.Ordered, c.Least, c.Most, len(c.Options))
	}
	if got := names(og.Game, objectsOf(c.Options)); !slices.Equal(sortedCopy(got), sortedCopy(chosen)) {
		t.Errorf("cards to order = %q, want the ones chosen to put on the bottom, %q", got, chosen)
	}
	bottom := names(og.Game, og.Library(2)[:2])
	slices.Reverse(bottom)
	if !slices.Equal(bottom, ordered) {
		t.Errorf("two bottom cards of player 2's library, from the top one = %q, want %q, the order chosen", bottom, ordered)
	}
}

// TestRule103_5_AMulliganShufflesTheHandIntoTheLibrary checks 103.5: a player who takes a mulligan shuffles their hand into their library before they draw seven cards,
// so the new hand isn't the cards they put in.
func TestRule103_5_AMulliganShufflesTheHandIntoTheLibrary(t *testing.T) {
	t.Parallel()

	og := newOpeningGame(t, model.FormatNoCommander, 3, map[model.PlayerID]int{1: 1})

	if len(og.hands[1]) < 2 {
		t.Fatalf("hands of player 1 asked about = %d, want at least 2", len(og.hands[1]))
	}
	if before, after := sortedCopy(og.hands[1][0]), sortedCopy(og.hands[1][1]); slices.Equal(before, after) {
		t.Errorf("player 1's hand after the mulligan = %q, the same as before: it wasn't shuffled into the library", after)
	}
}

// TestRule121_4_APlayerWhoCantDrawTheirWholeStartingHandLosesAsTheFirstTurnBegins checks 121.4, 704.5b, 103.8: the first turn begins once every opening hand is drawn,
// so a player whose library held fewer than seven cards has lost by the time a player receives priority in its upkeep.
func TestRule121_4_APlayerWhoCantDrawTheirWholeStartingHandLosesAsTheFirstTurnBegins(t *testing.T) {
	t.Parallel()

	og := newOpeningGameOf(t, model.FormatNoCommander, [][]string{distinctCards(), distinctCards()[:6], distinctCards()[:7]}, nil)

	if p, ok := engine.PriorityPlayer(og.Game); !ok || p != 0 || og.Step() != model.StepUpkeep {
		t.Fatalf("PriorityPlayer() = %d, %t in step %v, want 0 in the upkeep", p, ok, og.Step())
	}
	if got, want := []bool{og.HasLost(0), og.HasLost(1), og.HasLost(2)}, []bool{false, true, false}; !slices.Equal(got, want) {
		t.Errorf("players who have lost = %v, want %v: player 1 alone drew from an empty library", got, want)
	}
}

// TestOpeningHandChoicesAreWaitedForAndCloned checks that a game that waits for the declarations of mulligans, the cards to put on the bottom and their order, rather than have them made at once,
// comes to what making them at once does, and so does a clone made as it waits, given the same options; other options, where there are any, have it come to something else.
// Issue 40 decided that the declaration is asked through the Chooser like every other choice, and issue 53 that every choice is waited for.
func TestOpeningHandChoicesAreWaitedForAndCloned(t *testing.T) {
	t.Parallel()

	atOnce := newOpeningGame(t, model.FormatNoCommander, 2, map[model.PlayerID]int{1: 2})
	cfg, decks := formatConfig(model.FormatNoCommander, 2)
	for p := range decks {
		decks[p].Library = distinctCards()
	}
	cfg.Chooser, cfg.Seed = engine.Declining{}, 7
	g := mustNewGameWithOpeningHands(t, cfg, decks)

	steps := []struct {
		player model.PlayerID
		action model.Action
		chosen []int
		other  []int // other options that come to another game, if there are any
	}{
		{player: 0, action: model.ActionMulligan, chosen: []int{}},
		{player: 1, action: model.ActionMulligan, chosen: []int{0}, other: []int{}},
		{player: 1, action: model.ActionChooseToPutOnBottom, chosen: []int{0}, other: []int{1}},
		{player: 1, action: model.ActionMulligan, chosen: []int{0}, other: []int{}},
		{player: 1, action: model.ActionChooseToPutOnBottom, chosen: []int{0, 1}},
		{player: 1, action: model.ActionPutOnBottom, chosen: []int{1, 0}, other: []int{0, 1}},
		{player: 1, action: model.ActionMulligan, chosen: []int{}, other: []int{0}},
	}
	for _, step := range steps {
		c, ok := engine.Waiting(g)
		if !ok || c.Player != step.player || c.Purpose.Action != step.action {
			t.Fatalf("Waiting() = %+v, %t, want player %d's choice for %v", c, ok, step.player, step.action)
		}
		clone := g.Clone()
		var other *engine.Game
		if step.other != nil {
			other = g.Clone()
			mustChoose(t, other, step.other...)
		}
		mustChoose(t, g, step.chosen...)
		mustChoose(t, clone, step.chosen...)

		if got, want := state(clone), state(g); got != want {
			t.Errorf("clone came to\n%s, want\n%s", got, want)
		}
		if other != nil {
			if got, notWant := state(other), state(g); got == notWant {
				t.Errorf("other options for player %d's choice for %v came to the same game as the first:\n%s", step.player, step.action, got)
			}
		}
	}

	if c, ok := engine.Waiting(g); ok {
		t.Fatalf("Waiting() = %+v after the last choice, want none", c)
	}
	if got, want := state(g), state(atOnce.Game); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s, as when the choices are made at once", got, want)
	}
}

// state says what a game has come to, and which cards its libraries hold in which order, as the summary only has their identities, which don't tell the cards put on the bottom in another order apart.
func state(g *engine.Game) string {
	var s strings.Builder
	s.WriteString(summary(g))
	for p := range model.PlayerID(g.PlayerCount()) {
		fmt.Fprintln(&s, names(g, g.Library(p)))
	}
	return s.String()
}

// objectsOf returns the objects of the options.
func objectsOf(options []choices.Option) []model.ObjectID {
	ids := make([]model.ObjectID, len(options))
	for i, o := range options {
		ids[i] = o.Object
	}
	return ids
}

// sortedCopy returns the names in order.
func sortedCopy(names []string) []string {
	return slices.Sorted(slices.Values(names))
}

// openingGame is a game as it starts, with the choices of its opening hands recorded.
type openingGame struct {
	*engine.Game

	mulligans []model.PlayerID              // the players asked whether to take a mulligan, in order
	hands     map[model.PlayerID][][]string // the names of the cards of each player's hand each time they were asked whether to take a mulligan
	bottoms   []choices.Choice              // the choices of the cards to put on the bottom of a library
	handsThen [][]model.ObjectID            // the hand of the player of each of those choices as it was asked
	chosen    [][]string                    // the names of the cards each of those choices puts on the bottom
	orderings []choices.Choice              // the choices of the order of the cards put on the bottom of a library
	ordered   [][]string                    // the names of the cards each of those choices orders, the first one the highest
}

// zoneSizes is the number of cards in the hand and the library of a player.
type zoneSizes struct{ hand, library int }

// newOpeningGame starts a game of the format with n players, each with a library of 40 cards, in which player p takes want[p] mulligans,
// puts the first cards offered on the bottom of their library, and orders them from the last offered to the first.
func newOpeningGame(t *testing.T, format model.Format, n int, want map[model.PlayerID]int) *openingGame {
	t.Helper()

	return newOpeningGameOf(t, format, slices.Repeat([][]string{distinctCards()}, n), want)
}

// newOpeningGameOf is [newOpeningGame] for a game whose players have the libraries.
func newOpeningGameOf(t *testing.T, format model.Format, libraries [][]string, want map[model.PlayerID]int) *openingGame {
	t.Helper()

	cfg, decks := formatConfig(format, len(libraries))
	for p := range decks {
		decks[p].Library = libraries[p]
	}
	og := &openingGame{hands: map[model.PlayerID][][]string{}}
	taken := map[model.PlayerID]int{}
	cfg.Chooser = picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		action := c.Purpose.Action
		if action == model.ActionMulligan {
			og.mulligans = append(og.mulligans, c.Player)
			og.hands[c.Player] = append(og.hands[c.Player], names(v, v.Hand(c.Player)))
			taken[c.Player]++
			if taken[c.Player] <= want[c.Player] {
				return []int{0}
			}
			return []int{}
		}
		if action == model.ActionChooseToPutOnBottom {
			og.bottoms = append(og.bottoms, c)
			og.handsThen = append(og.handsThen, v.Hand(c.Player))
			chosen := make([]int, min(c.Most, len(c.Options)))
			var chosenNames []string
			for i := range chosen {
				chosen[i] = i
				chosenNames = append(chosenNames, v.Name(c.Options[i].Object))
			}
			og.chosen = append(og.chosen, chosenNames)
			return chosen
		}
		if action == model.ActionPutOnBottom {
			og.orderings = append(og.orderings, c)
			ordering := make([]int, min(c.Most, len(c.Options)))
			var orderedNames []string
			for i := range ordering {
				ordering[i] = len(ordering) - 1 - i
				orderedNames = append(orderedNames, v.Name(c.Options[ordering[i]].Object))
			}
			og.ordered = append(og.ordered, orderedNames)
			return ordering
		}
		return nil
	}}
	cfg.Seed = 7
	og.Game = mustNewGameWithOpeningHands(t, cfg, decks)
	return og
}

// sizes returns the number of cards in the hand and the library of each player.
func (og *openingGame) sizes() []zoneSizes {
	sizes := make([]zoneSizes, og.PlayerCount())
	for p := range sizes {
		sizes[p] = zoneSizes{hand: len(og.Hand(model.PlayerID(p))), library: og.LibrarySize(model.PlayerID(p))}
	}
	return sizes
}

// sizesOf returns the sizes of the zones of players whose hands have the sizes, and whose libraries hold all the other cards.
func sizesOf(hands ...int) []zoneSizes {
	sizes := make([]zoneSizes, len(hands))
	for p, hand := range hands {
		sizes[p] = zoneSizes{hand: hand, library: openingLibrary - hand}
	}
	return sizes
}

// timesAsked returns how many times player p was asked whether to take a mulligan.
func (og *openingGame) timesAsked(p model.PlayerID) int {
	return len(og.hands[p])
}

// handSizesAsked returns the size of the hand of player p each time they were asked whether to take a mulligan.
func (og *openingGame) handSizesAsked(p model.PlayerID) []int {
	var sizes []int
	for _, hand := range og.hands[p] {
		sizes = append(sizes, len(hand))
	}
	return sizes
}
