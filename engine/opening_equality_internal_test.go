package engine

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/model"
)

// TestOpeningDoesAsTheGameDid checks #277: the opening of the game does what the old Game methods it replaces do, from games of 2 to 4 players who have nothing yet to their first turn,
// and on each state of the corpus, whose players put a deck in their zones again and come to hands again. It goes with the old code.
func TestOpeningDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	openings := mustOpenings(t)
	for _, s := range mustCorpus(t) {
		decks := slices.Repeat([]Deck{{Commanders: []string{atraxaName}, Library: distinctLibrary(10)}}, s.game.PlayerCount())
		openings = append(openings, openingCase{state: s, decks: decks, mulligans: []int{2, 0, 3, 1, 1}, begin: func(*Game) {}})
	}
	for _, o := range openings {
		t.Run(o.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, o.state, o.by(oldOpening), o.by(newOpening)); diff != "" {
				t.Errorf("%s: the old and the new opening of the game differ (-old +new):\n%s", o.name, diff)
			}
		})
	}
}

// openingCode is one side of the comparison: the old Game methods, or the opening through its port.
type openingCode struct {
	putDeck          func(g *Game, p PlayerID, deck Deck) error
	drawOpeningHands func(g *Game)
}

var oldOpening = openingCode{ //nolint:gochecknoglobals // a read-only table of the test
	putDeck:          (*Game).setUpPlayer,
	drawOpeningHands: (*Game).openingHands,
}

var newOpening = openingCode{ //nolint:gochecknoglobals // a read-only table of the test
	putDeck: func(g *Game, p PlayerID, deck Deck) error {
		return g.opening.putDeck((*openingPort)(g), p, deck)
	},
	drawOpeningHands: func(g *Game) { g.opening.drawOpeningHands((*openingPort)(g)) },
}

// openingCase is a state a game opens from, with the decks of its players, how many mulligans each takes if they may, and how the game begins once they have their opening hands.
type openingCase struct {
	state

	decks     []Deck
	mulligans []int
	begin     func(g *Game)
}

// by opens the game with the code, telling what each deck's setup returned and the game it came to, then each choice asked and answered.
func (o openingCase) by(code openingCode) func(g *Game) any {
	return func(g *Game) any {
		var came []string
		for p := range g.players.Count() {
			err := code.putDeck(g, p, o.decks[p])
			came = append(came, fmt.Sprintf("player %d: %v, of an unknown card %t", p, err, errors.Is(err, ErrUnknownCard)), string(g.fingerprint(nil)))
		}
		asking := g.chooser
		g.chooser = &mulliganing{Chooser: asking, left: slices.Clone(o.mulligans), log: func(line string) { came = append(came, line) }}
		code.drawOpeningHands(g)
		g.chooser = asking
		o.begin(g)
		return came
	}
}

// mulliganing is a chooser that takes the mulligans each player has left to take, and puts on the bottom the last cards offered, in the opposite order; it leaves any other choice to the one it wraps.
type mulliganing struct {
	Chooser

	left []int
	log  func(line string)
}

func (m *mulliganing) Choose(g *Game, c Choice) (chosen []int, now bool) {
	switch action := c.Purpose.Action; {
	case action == model.ActionMulligan && m.left[c.Player] > 0:
		m.left[c.Player]--
		chosen = []int{0}
	case action == model.ActionChooseToPutOnBottom || action == model.ActionPutOnBottom:
		for i := range c.Most {
			chosen = append(chosen, len(c.Options)-1-i)
		}
	case action != model.ActionMulligan:
		return m.Chooser.Choose(g, c)
	}
	m.log(fmt.Sprintf("%+v: %v of hand %v", c, chosen, g.Hand(c.Player)))
	return chosen, true
}

const atraxaName = "Atraxa, Praetors' Voice"

// distinctLibrary returns the names of n different cards.
func distinctLibrary(n int) []string {
	names := make([]string, n)
	for i, c := range cards.All()[:n] {
		names[i] = c.Front().Name
	}
	return names
}

// mustOpenings returns games whose players have nothing yet: of 2 to 4 players, with a commander, two or none, whose first mulligan is free or not (103.5c, 903.12g), in which players take none,
// several or every one they may (103.5), with libraries that hold fewer cards than a hand, or than the cards to put on the bottom, and one that names no card.
func mustOpenings(t *testing.T) []openingCase {
	t.Helper()

	full := Deck{Library: distinctLibrary(40)}
	led := Deck{Commanders: []string{atraxaName}, Library: full.Library}
	pair := Deck{Commanders: []string{"Rograkh, Son of Rohgahh", "Ishai, Ojutai Dragonspeaker"}, Library: full.Library}
	few, none := Deck{Library: distinctLibrary(3)}, Deck{}
	openings := []struct {
		name      string
		format    Format
		decks     []Deck
		mulligans []int
	}{
		{name: "two_keep", format: FormatNoCommander, decks: []Deck{full, full}, mulligans: []int{0, 0}},
		{name: "two_one_mulligan", format: FormatNoCommander, decks: []Deck{full, full}, mulligans: []int{0, 1}},
		{name: "two_several", format: FormatNoCommander, decks: []Deck{full, full}, mulligans: []int{3, 2}},
		{name: "two_every_mulligan", format: FormatNoCommander, decks: []Deck{full, full}, mulligans: []int{100, 1}},
		{name: "two_commander", format: FormatCommander, decks: []Deck{led, pair}, mulligans: []int{1, 2}},
		{name: "two_brawl", format: FormatBrawl, decks: []Deck{led, led}, mulligans: []int{1, 3}},
		{name: "two_brawl_every_mulligan", format: FormatBrawl, decks: []Deck{led, led}, mulligans: []int{0, 100}},
		{name: "three_keep", format: FormatNoCommander, decks: []Deck{full, full, full}, mulligans: []int{0, 0, 0}},
		{name: "three_several", format: FormatNoCommander, decks: []Deck{full, full, full}, mulligans: []int{2, 0, 3}},
		{name: "three_every_mulligan", format: FormatNoCommander, decks: []Deck{full, full, full}, mulligans: []int{0, 100, 1}},
		{name: "four_commander_keep", format: FormatCommander, decks: []Deck{led, pair, led, led}, mulligans: []int{0, 0, 0, 0}},
		{name: "four_commander", format: FormatCommander, decks: []Deck{led, pair, led, led}, mulligans: []int{3, 0, 1, 4}},
		{name: "four_brawl", format: FormatBrawl, decks: []Deck{led, led, pair, led}, mulligans: []int{0, 1, 2, 3}},
		{name: "four_no_commander", format: FormatCommander, decks: []Deck{full, led, full, full}, mulligans: []int{1, 2, 0, 2}},
		{name: "few_cards", format: FormatNoCommander, decks: []Deck{full, few}, mulligans: []int{1, 2}},
		{name: "fewer_cards_than_mulligans", format: FormatNoCommander, decks: []Deck{few, full, full}, mulligans: []int{6, 1, 0}},
		{name: "no_cards", format: FormatNoCommander, decks: []Deck{none, full}, mulligans: []int{2, 0}},
		{name: "unknown_card", format: FormatNoCommander, decks: []Deck{full, {Library: []string{"Island", "No Such Card", "Forest"}}}, mulligans: []int{0, 1}},
	}
	cases := make([]openingCase, len(openings))
	for i, o := range openings {
		cfg := mustCorpusConfig(t, DefaultChooser{})
		cfg.Format, cfg.Seed = o.format, uint64(i)
		g, err := newGameOf(cfg, len(o.decks))
		if err != nil {
			t.Fatalf("%s: newGameOf() returned unexpected error: %v", o.name, err)
		}
		cases[i] = openingCase{name: "opening_" + o.name, game: g, playedOn: map[string]bool{}, decks: o.decks, mulligans: o.mulligans,
			begin: func(g *Game) { g.turn.BeginStep((*turnPort)(g), StepUntap) }}
	}
	return cases
}
