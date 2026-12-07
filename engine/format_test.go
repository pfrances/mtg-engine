package engine_test

import (
	"errors"
	"fmt"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// formatConfig returns the configuration of a game of the format, with n players: each has Atraxa as their commander in a format with commanders, and no library.
func formatConfig(format engine.Format, n int) engine.Config {
	cfg := engine.Config{Format: format, Players: make([]engine.PlayerConfig, n)}
	if format != engine.FormatNoCommander {
		for p := range cfg.Players {
			cfg.Players[p].Commanders = []string{atraxa}
		}
	}
	return cfg
}

// TestRule103_4_StartingLifeDependsOnTheFormat checks 103.4, 103.4c, 103.4d, 903.12f: each player starts with 20 life, 40 in a Commander game,
// and in a Brawl game 25 if it has two players, 30 if more.
func TestRule103_4_StartingLifeDependsOnTheFormat(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		format  engine.Format
		players int
		want    int
	}{
		{engine.FormatNoCommander, 2, 20},
		{engine.FormatNoCommander, 4, 20},
		{engine.FormatCommander, 2, 40},
		{engine.FormatCommander, 4, 40},
		{engine.FormatBrawl, 2, 25},
		{engine.FormatBrawl, 3, 30},
		{engine.FormatBrawl, 4, 30},
	} {
		t.Run(fmt.Sprintf("format_%d_players_%d", test.format, test.players), func(t *testing.T) {
			t.Parallel()

			g := mustNewGameFrom(t, formatConfig(test.format, test.players))

			for p := range engine.PlayerID(test.players) {
				if got := g.Life(p); got != test.want {
					t.Errorf("Life(%d) at the start of a %d-player game of format %d = %d, want %d", p, test.players, test.format, got, test.want)
				}
			}
		})
	}
}

// TestRule704_6c_OnlyACommanderGameHasCommanderDamage checks 704.6c, 903.12h: 21 combat damage from the same commander makes a player lose a Commander game,
// but not a Brawl game, nor a game without commanders.
func TestRule704_6c_OnlyACommanderGameHasCommanderDamage(t *testing.T) {
	t.Parallel()

	legendary := model.Permanent(model.CopiableValues{
		Name: "Legend", Types: engine.NewTypeSet(engine.CardTypeCreature), Supertypes: engine.NewSupertypeSet(engine.SupertypeLegendary), Power: 1, Toughness: 1,
	})
	for _, test := range []struct {
		format   engine.Format
		wantLost bool
	}{
		{engine.FormatCommander, true},
		{engine.FormatBrawl, false},
		{engine.FormatNoCommander, false},
	} {
		t.Run(fmt.Sprintf("format_%d", test.format), func(t *testing.T) {
			t.Parallel()

			cfg := formatConfig(test.format, 2)
			cfg.Catalog = mustCatalog(t, legendary)
			g := mustNewGameFrom(t, cfg)
			if test.format == engine.FormatNoCommander {
				engine.PutCommanderInCommandZone(g, 0, legendary)
			}
			engine.DealCommanderDamage(g, 1, commanderOf(g, 0), 21)

			g.PassPriority()

			if got := g.HasLost(1); got != test.wantLost {
				t.Errorf("HasLost(1) with 21 combat damage from a commander in format %d = %t, want %t", test.format, got, test.wantLost)
			}
		})
	}
}

// TestRule103_8_TheDrawIsSkippedOnlyInATwoPlayerGame checks 103.8a, 103.8c: whatever the format, the starting player skips the draw step of their first turn in a two-player game, and in no other.
func TestRule103_8_TheDrawIsSkippedOnlyInATwoPlayerGame(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		format  engine.Format
		players int
		want    int
	}{
		{engine.FormatNoCommander, 2, 0},
		{engine.FormatCommander, 2, 0},
		{engine.FormatBrawl, 2, 0},
		{engine.FormatNoCommander, 3, 1},
		{engine.FormatCommander, 3, 1},
		{engine.FormatBrawl, 3, 1},
	} {
		t.Run(fmt.Sprintf("format_%d_players_%d", test.format, test.players), func(t *testing.T) {
			t.Parallel()

			cfg := formatConfig(test.format, test.players)
			for p := range cfg.Players {
				cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
			}
			g := mustNewGameFrom(t, cfg)
			before := len(g.Hand(0))

			mustPassUntil(t, g, 1, engine.StepPrecombatMain)

			if got := len(g.Hand(0)) - before; got != test.want {
				t.Errorf("cards the starting player drew on turn 1 of a %d-player game of format %d = %d, want %d", test.players, test.format, got, test.want)
			}
		})
	}
}

// TestNewGameChecksTheFormat checks what NewGame refuses: no format, a commander in a game without commanders, and in a Commander or Brawl game a player without exactly one commander.
// Issue 40 decided that the zero Format is an error rather than a default, and that a second commander waits for the pairs to be validated.
func TestNewGameChecksTheFormat(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		mutate  func(*engine.Config)
		wantErr error
	}{
		{"no_format", func(c *engine.Config) { c.Format = 0 }, engine.ErrNoFormat},
		{"unknown_format", func(c *engine.Config) { c.Format = 99 }, engine.ErrNoFormat},
		{"commander_in_a_game_without_commanders", func(c *engine.Config) { c.Format = engine.FormatNoCommander }, engine.ErrCommandersNotAllowed},
		{"commander_game_without_a_commander", func(c *engine.Config) { c.Players[1].Commanders = nil }, engine.ErrWrongCommanderCount},
		{"commander_game_with_two_commanders", func(c *engine.Config) { c.Players[0].Commanders = []string{atraxa, atraxa} }, engine.ErrWrongCommanderCount},
		{"brawl_game_without_a_commander", func(c *engine.Config) { c.Format = engine.FormatBrawl; c.Players[0].Commanders = nil }, engine.ErrWrongCommanderCount},
		{"brawl_game_with_two_commanders", func(c *engine.Config) {
			c.Format = engine.FormatBrawl
			c.Players[0].Commanders = []string{atraxa, atraxa}
		}, engine.ErrWrongCommanderCount},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cfg := formatConfig(engine.FormatCommander, 2)
			cfg.Catalog = mustCatalog(t)
			test.mutate(&cfg)
			if _, err := engine.NewGame(cfg); !errors.Is(err, test.wantErr) {
				t.Errorf("NewGame() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}
