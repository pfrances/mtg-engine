package sim_test

// A series of seeded games between decks, and what it reports of each (#608).

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// basics returns a series between two decks without commanders, of twenty Mountains and twenty Forests, left as turn 3 begins.
func basics(t *testing.T, games int) sim.Series {
	t.Helper()

	return sim.Series{
		Config:  engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)},
		Decks:   []engine.Deck{{Library: times(20, "Mountain")}, {Library: times(20, "Forest")}},
		Games:   games,
		Options: sim.PlayOptions{StopAfter: 2},
	}
}

func mustPlay(t *testing.T, s sim.Series) sim.Report {
	t.Helper()

	report, err := s.Play()
	if err != nil {
		t.Fatalf("Play() returned unexpected error: %v", err)
	}
	return report
}

// TestSeriesMovesEachDeckFromSeatToSeat plays two games between two decks, each deck once as the starting player, who draws no card in the two turns (103.8a),
// and once as the other, who draws one: each deck draws fifteen cards, and a deck kept in its seat would draw fourteen or sixteen.
func TestSeriesMovesEachDeckFromSeatToSeat(t *testing.T) {
	t.Parallel()

	report := mustPlay(t, basics(t, 2))

	if report.Games != 2 || len(report.Decks) != 2 {
		t.Fatalf("report = %+v, want two games and two decks", report)
	}
	for i, name := range []string{"Mountain", "Forest"} {
		deck := report.Decks[i]
		if len(deck.Cards) != 1 || deck.Cards[0].Name != name || deck.Cards[0].Copies != 20 || deck.Cards[0].Drawn != 15 {
			t.Errorf("deck %d's cards = %+v, want 20 copies of %s drawn 15 times", i, deck.Cards, name)
		}
		if deck.Unfinished != 2 || deck.Games() != 2 {
			t.Errorf("deck %d = %d unfinished of %d games, want 2 of 2", i, deck.Unfinished, deck.Games())
		}
	}
}

// TestSeriesPlaysEachDeckAsOftenInEachSeat plays a series of three games between two decks, which is rounded up to four.
func TestSeriesPlaysEachDeckAsOftenInEachSeat(t *testing.T) {
	t.Parallel()

	if got := mustPlay(t, basics(t, 3)).Games; got != 4 {
		t.Errorf("Games = %d, want 4", got)
	}
}

// TestSeriesReportsTheWinsAndTheWinningTurns plays a deck of eight cards against one of twenty, which its player loses with as they draw from an empty library (704.5b):
// on turn 5, their third, as the starting player, and on turn 4, their second, otherwise. The other player has had two turns both times.
func TestSeriesReportsTheWinsAndTheWinningTurns(t *testing.T) {
	t.Parallel()

	s := basics(t, 2)
	s.Decks[0].Library = times(8, "Mountain")
	s.Options.StopAfter = 10

	report := mustPlay(t, s)

	if got := report.Decks[0]; got.Losses != 2 || got.Games() != 2 || len(got.Wins) != 0 {
		t.Errorf("the deck of eight cards = %+v, want two losses in two games", got)
	}
	want := []sim.Turn{{Own: 2, Game: 5}, {Own: 2, Game: 4}}
	if got := report.Decks[1]; !slices.Equal(got.Wins, want) || got.Games() != 2 {
		t.Errorf("the other deck = %+v, want a win on each of %+v", got, want)
	}
}

// TestSeriesReportsTheDraws has each player of a library of three cards lose at once, as they can't draw their opening hand (104.4a).
func TestSeriesReportsTheDraws(t *testing.T) {
	t.Parallel()

	s := basics(t, 2)
	s.Decks[0].Library, s.Decks[1].Library = times(3, "Mountain"), times(3, "Forest")

	report := mustPlay(t, s)

	for i, deck := range report.Decks {
		if deck.Draws != 2 || deck.Games() != 2 {
			t.Errorf("deck %d = %d draws of %d games, want 2 of 2", i, deck.Draws, deck.Games())
		}
		if got := deck.Cards[0]; got.InHand != 6 {
			t.Errorf("deck %d held %d of its cards in two games, want 6", i, got.InHand)
		}
	}
}

// TestSeriesReportsAFaultyGameBySeedAndGoesOn has each game come to a fault, as the chooser answers the mulligan with no option of it: the series plays them all,
// and none is a result of a deck.
func TestSeriesReportsAFaultyGameBySeedAndGoesOn(t *testing.T) {
	t.Parallel()

	s := basics(t, 2)
	s.Seed, s.Config.Chooser = 7, illegal{}

	report := mustPlay(t, s)

	if report.Games != 2 || len(report.Faulty) != 2 || report.Faulty[0].Seed != 7 || report.Faulty[1].Seed != 8 || !errors.Is(report.Faulty[1].Err, engine.ErrIllegalChoice) {
		t.Errorf("report = %d games, faulty %+v, want the games of seeds 7 and 8, faulty for an illegal choice", report.Games, report.Faulty)
	}
	for i, deck := range report.Decks {
		if deck.Games() != 0 || deck.Cards[0].Drawn != 0 {
			t.Errorf("deck %d = %+v, want nothing counted", i, deck)
		}
	}
}

// TestSeriesReportsAGameThatPanicsAsFaultyAndGoesOn has each game panic, as the chooser does at the mulligan: a panic doesn't end the series (#608).
func TestSeriesReportsAGameThatPanicsAsFaultyAndGoesOn(t *testing.T) {
	t.Parallel()

	s := basics(t, 2)
	s.Config.Chooser = panicking{}

	report := mustPlay(t, s)

	if report.Games != 2 || len(report.Faulty) != 2 || !strings.Contains(report.Faulty[1].Err.Error(), "no answer to give") {
		t.Errorf("report = %d games, faulty %+v, want two games, faulty for the panic", report.Games, report.Faulty)
	}
	for i, deck := range report.Decks {
		if deck.Games() != 0 {
			t.Errorf("deck %d = %+v, want nothing counted", i, deck)
		}
	}
}

// panicking panics as it is asked for a mulligan.
type panicking struct{}

func (panicking) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionMulligan {
		panic("no answer to give") //nolint:forbidigo // a test double of a game at fault
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// illegal answers a mulligan with an option it doesn't offer.
type illegal struct{}

func (illegal) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionMulligan {
		return []int{len(c.Options)}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestSeriesRefusesWhatNoGameCanBePlayedWith checks that a series that can't be played is an error, and no report of faulty games.
func TestSeriesRefusesWhatNoGameCanBePlayedWith(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		change func(*sim.Series)
	}{
		{name: "no games", change: func(s *sim.Series) { s.Games = 0 }},
		{name: "no turn to stop after", change: func(s *sim.Series) { s.Options.StopAfter = 0 }},
		{name: "no decks", change: func(s *sim.Series) { s.Decks = nil }},
		{name: "a card the catalog lacks", change: func(s *sim.Series) { s.Decks[1].Library = times(20, "Black Lotus") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := basics(t, 2)
			tc.change(&s)
			if _, err := s.Play(); err == nil {
				t.Errorf("Play() returned no error")
			}
		})
	}
}

// TestSeriesCountsEachGameOfItsSeed plays the games of a series one by one with a tally, game i of seed Seed+i with deck d in seat d+i, and compares what they add up to
// with what the series reports of them.
func TestSeriesCountsEachGameOfItsSeed(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("plays whole games, which takes seconds")
	}

	const seed, decks = 11, commanderPlayers
	s := sim.Series{
		Config: engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t)},
		Decks:  mustSimulatedDecks(t), Games: decks, Seed: seed,
		Options: sim.PlayOptions{StopAfter: simulationTurnLimit},
	}

	want := make([]map[string]sim.CardReport, decks)
	for d := range want {
		want[d] = map[string]sim.CardReport{}
	}
	wins := make([][]sim.Turn, decks)
	for i := range decks {
		seated := make([]engine.Deck, decks)
		for d := range decks {
			seated[(d+i)%decks] = s.Decks[d]
		}
		var tally sim.Tally
		cfg := s.Config
		cfg.Seed, cfg.Observer = seed+uint64(i), &tally
		g, err := engine.NewGame(cfg, seated)
		if err != nil {
			t.Fatalf("NewGame() returned unexpected error: %v", err)
		}
		if err := sim.Play(g, sim.PlayOptions{Seed: cfg.Seed, StopAfter: simulationTurnLimit}, nil); err != nil {
			t.Fatalf("Play() returned unexpected error: %v", err)
		}
		players := tally.Players(g)
		for d := range decks {
			player := players[(d+i)%decks]
			if player.Outcome == sim.OutcomeWon {
				wins[d] = append(wins[d], player.WonOn)
			}
			for name, c := range player.Cards {
				sum := want[d][name]
				sum.Drawn, sum.Cast, sum.CastByOthers, sum.InHand = sum.Drawn+c.Drawn, sum.Cast+c.Cast, sum.CastByOthers+c.CastByOthers, sum.InHand+c.InHand
				if c.FirstCast != (sim.Turn{}) {
					sum.FirstCasts = append(sum.FirstCasts, c.FirstCast)
				}
				want[d][name] = sum
			}
		}
	}

	for d, deck := range mustPlay(t, s).Decks {
		if !slices.Equal(deck.Wins, wins[d]) {
			t.Errorf("deck %d won on %+v, want %+v", d, deck.Wins, wins[d])
		}
		for _, got := range deck.Cards {
			sum := want[d][got.Name]
			sum.Name, sum.Copies = got.Name, got.Copies
			if !reflect.DeepEqual(got, sum) {
				t.Errorf("deck %d: %+v, want %+v", d, got, sum)
			}
		}
	}
}
