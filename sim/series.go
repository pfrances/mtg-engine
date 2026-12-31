package sim

import (
	"fmt"
	"maps"
	"runtime/debug"
	"slices"

	"mtg-engine/engine"
)

// Series is a number of games between decks, each seeded, so that the same series gives the same [Report].
type Series struct {
	Config engine.Config // how each game is set up; its Seed and Observer are the series'
	Decks  []engine.Deck // one a player, two or more
	// Games is how many games are played, 1 or more, rounded up to a multiple of the number of decks: each deck plays as often in each seat.
	// The decks sit in the same order around the table in every game.
	Games   int
	Seed    uint64      // game i, from 0, has this plus i as its seed, and the agent's
	Options PlayOptions // how each game is played; its Seed is the series'
}

// Play plays the games and reports them. A game that stops on a fault, an error of the play or a panic is reported in [Report.Faulty], and the series goes on.
// It returns an error for a series of no games or without [PlayOptions.StopAfter], and for a game that can't be started ([engine.NewGame]).
func (s Series) Play() (Report, error) {
	if s.Games < 1 || s.Options.StopAfter < 1 {
		return Report{}, fmt.Errorf("playing %d games, stopped after turn %d: want 1 game or more, and a turn to stop after, 1 or later", s.Games, s.Options.StopAfter)
	}
	report := Report{Decks: s.deckReports()}
	seats := len(s.Decks)
	for report.Games = 0; report.Games < s.Games || report.Games%seats != 0; report.Games++ {
		seed := s.Seed + uint64(report.Games) //nolint:gosec // a count of games, never negative
		players, fault, err := s.playGame(report.Games, seed)
		if err != nil {
			return Report{}, fmt.Errorf("starting the game of seed %d: %w", seed, err)
		}
		if fault != nil {
			report.Faulty = append(report.Faulty, FaultyGame{Seed: seed, Err: fault})
			continue
		}
		for d := range report.Decks {
			report.Decks[d].count(players[s.seat(d, report.Games)])
		}
	}
	return report, nil
}

// playGame plays game i of the series with that seed and returns what was counted of each player, by seat.
// fault is what stopped the game, a panic of it included, so that one game doesn't lose the others; err says the game couldn't be started.
func (s Series) playGame(i int, seed uint64) (players []PlayerTally, fault, err error) {
	defer func() {
		if r := recover(); r != nil {
			players, fault, err = nil, fmt.Errorf("the game panicked: %v\n%s", r, debug.Stack()), nil
		}
	}()
	g, tally, err := s.newGame(i, seed)
	if err != nil {
		return nil, nil, err
	}
	options := s.Options
	options.Seed = seed
	if err := Play(g, options, nil); err != nil {
		return nil, err, nil
	}
	return tally.Players(g), nil, nil
}

// seat returns the seat of deck d in game i: each game, every deck sits at the next one.
func (s Series) seat(d, i int) int { return (d + i) % len(s.Decks) }

// newGame starts game i of the series with that seed, and the tally that observes it.
func (s Series) newGame(i int, seed uint64) (*engine.Game, *Tally, error) {
	seated := make([]engine.Deck, len(s.Decks))
	for d, deck := range s.Decks {
		seated[s.seat(d, i)] = deck
	}
	tally := &Tally{}
	cfg := s.Config
	cfg.Seed, cfg.Observer = seed, tally
	g, err := engine.NewGame(cfg, seated)
	return g, tally, err
}

// deckReports returns the report of each deck before any game.
func (s Series) deckReports() []DeckReport {
	reports := make([]DeckReport, len(s.Decks))
	for d, deck := range s.Decks {
		copies := map[string]int{}
		for _, name := range slices.Concat(deck.Commanders, deck.Library) {
			copies[name]++
		}
		for _, name := range slices.Sorted(maps.Keys(copies)) {
			reports[d].Cards = append(reports[d].Cards, CardReport{Name: name, Copies: copies[name]})
		}
	}
	return reports
}

// count adds what the deck's player did in a game.
func (d *DeckReport) count(player PlayerTally) {
	switch player.Outcome {
	case OutcomeWon:
		d.Wins = append(d.Wins, player.WonOn)
	case OutcomeLost:
		d.Losses++
	case OutcomeDrawn:
		d.Draws++
	case OutcomeUnfinished:
		d.Unfinished++
	}
	for i := range d.Cards {
		c, did := &d.Cards[i], player.Cards[d.Cards[i].Name]
		c.Drawn += did.Drawn
		c.Cast += did.Cast
		c.CastByOthers += did.CastByOthers
		c.InHand += did.InHand
		if did.FirstCast != (Turn{}) {
			c.FirstCasts = append(c.FirstCasts, did.FirstCast)
		}
	}
}
