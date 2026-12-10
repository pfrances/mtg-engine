package engine_test

import (
	"errors"
	"fmt"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule103_4_StartingLifeDependsOnTheFormat checks 103.4, 103.4c, 103.4d, 903.12f: each player starts with 20 life, 40 in a Commander game,
// and in a Brawl game 25 if it has two players, 30 if more.
func TestRule103_4_StartingLifeDependsOnTheFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format  engine.Format
		players int
		want    int
	}{
		{format: engine.FormatNoCommander, players: 2, want: 20},
		{format: engine.FormatNoCommander, players: 4, want: 20},
		{format: engine.FormatCommander, players: 2, want: 40},
		{format: engine.FormatCommander, players: 4, want: 40},
		{format: engine.FormatBrawl, players: 2, want: 25},
		{format: engine.FormatBrawl, players: 3, want: 30},
		{format: engine.FormatBrawl, players: 4, want: 30},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("format_%d_players_%d", tc.format, tc.players), func(t *testing.T) {
			t.Parallel()

			cfg, decks := formatConfig(tc.format, tc.players)
			g := mustNewGameFrom(t, cfg, decks)

			for p := range engine.PlayerID(tc.players) {
				if got := g.Life(p); got != tc.want {
					t.Errorf("Life(%d) at the start of a %d-player game of format %d = %d, want %d", p, tc.players, tc.format, got, tc.want)
				}
			}
		})
	}
}

// TestRule704_6c_OnlyACommanderGameHasCommanderDamage checks 704.6c, 903.12h: 21 combat damage from the same commander makes a player lose a Commander game, but not a Brawl game.
func TestRule704_6c_OnlyACommanderGameHasCommanderDamage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format   engine.Format
		wantLost bool
	}{
		{format: engine.FormatCommander, wantLost: true},
		{format: engine.FormatBrawl, wantLost: false},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("format_%d", tc.format), func(t *testing.T) {
			t.Parallel()

			cfg, decks := formatConfig(tc.format, 2)
			g := mustNewGameFrom(t, cfg, decks)
			engine.DealCommanderDamage(g, 1, commanderOf(g, 0), 21)

			g.PassPriority()

			if got := g.HasLost(1); got != tc.wantLost {
				t.Errorf("HasLost(1) with 21 combat damage from a commander in format %d = %t, want %t", tc.format, got, tc.wantLost)
			}
		})
	}
}

// TestRule704_6c_ACommanderDamageIsIgnoredInAGameWithoutCommanders checks 704.6c: a legendary creature the test calls a commander does no commander damage in a game without commanders.
func TestRule704_6c_ACommanderDamageIsIgnoredInAGameWithoutCommanders(t *testing.T) {
	t.Parallel()

	legendary := model.Permanent(model.CopiableValues{
		Name: "Legend", Types: engine.NewTypeSet(engine.CardTypeCreature), Supertypes: engine.NewSupertypeSet(engine.SupertypeLegendary), Power: 1, Toughness: 1,
	})
	cfg, decks := formatConfig(engine.FormatNoCommander, 2)
	cfg.Catalog = mustCatalog(t, legendary)
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutCommanderInCommandZone(g, 0, legendary)
	engine.DealCommanderDamage(g, 1, commanderOf(g, 0), 21)

	g.PassPriority()

	if g.HasLost(1) {
		t.Error("HasLost(1) with 21 combat damage from a commander in a game without commanders = true, want false")
	}
}

// TestRule103_8_TheDrawIsSkippedOnlyInATwoPlayerGame checks 103.8a, 103.8c: whatever the format, the starting player skips the draw step of their first turn in a two-player game, and in no other.
func TestRule103_8_TheDrawIsSkippedOnlyInATwoPlayerGame(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format  engine.Format
		players int
		want    int
	}{
		{format: engine.FormatNoCommander, players: 2, want: 0},
		{format: engine.FormatCommander, players: 2, want: 0},
		{format: engine.FormatBrawl, players: 2, want: 0},
		{format: engine.FormatNoCommander, players: 3, want: 1},
		{format: engine.FormatCommander, players: 3, want: 1},
		{format: engine.FormatBrawl, players: 3, want: 1},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("format_%d_players_%d", tc.format, tc.players), func(t *testing.T) {
			t.Parallel()

			cfg, decks := formatConfig(tc.format, tc.players)
			for p := range decks {
				decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
			}
			g := mustNewGameFrom(t, cfg, decks)
			before := len(g.Hand(0))

			mustPassUntil(t, g, 1, engine.StepPrecombatMain)

			if got := len(g.Hand(0)) - before; got != tc.want {
				t.Errorf("cards the starting player drew on turn 1 of a %d-player game of format %d = %d, want %d", tc.players, tc.format, got, tc.want)
			}
		})
	}
}

// TestNewGameChecksTheFormat checks that NewGame refuses what [engine.CheckCommanders] refuses, with the sentinel the check gives and the rule it names (its table has every case),
// for the second player as for the first.
// Issue 40 decided that the zero Format is an error rather than a default.
func TestNewGameChecksTheFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mutate   func(*engine.Config, []engine.Deck)
		wantErr  error
		wantRule string // "" if the refusal is no *CommanderError
	}{
		{name: "no_format", mutate: func(c *engine.Config, _ []engine.Deck) { c.Format = 0 }, wantErr: engine.ErrNoFormat},
		{name: "unknown_format", mutate: func(c *engine.Config, _ []engine.Deck) { c.Format = 99 }, wantErr: engine.ErrNoFormat},
		{name: "commander_in_a_game_without_commanders", mutate: func(c *engine.Config, _ []engine.Deck) { c.Format = engine.FormatNoCommander }, wantErr: engine.ErrCommandersNotAllowed},
		{name: "commander_game_without_a_commander", mutate: func(_ *engine.Config, decks []engine.Deck) { decks[1].Commanders = nil }, wantErr: engine.ErrWrongCommanderCount, wantRule: "903.3"},
		{name: "a_commander_that_cant_be_one", mutate: func(_ *engine.Config, decks []engine.Deck) { decks[1].Commanders = []string{"Sol Ring"} }, wantErr: engine.ErrCantBeCommander, wantRule: "903.3"},
		{name: "a_pair_that_cant_pair", mutate: func(_ *engine.Config, decks []engine.Deck) { decks[1].Commanders = []string{thalia, karador} }, wantErr: engine.ErrCommandersCantPair, wantRule: "702.124a"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg, decks := formatConfig(engine.FormatCommander, 2)
			cfg.Catalog = mustCatalog(t)
			tc.mutate(&cfg, decks)

			_, err := engine.NewGame(cfg, decks)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("NewGame() error = %v, want %v", err, tc.wantErr)
			}
			gotRule := ""
			if ce, ok := errors.AsType[*engine.CommanderError](err); ok {
				gotRule = ce.Rule
			}
			if gotRule != tc.wantRule {
				t.Errorf("NewGame() error = %v, names the rule %q, want %q", err, gotRule, tc.wantRule)
			}
		})
	}
}
