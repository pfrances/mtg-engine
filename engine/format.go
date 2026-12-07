package engine

import (
	"errors"
	"fmt"
)

// Format is the kind of game, as far as the rules of the game itself differ: whether it has commanders, and which of the Commander options it uses (903.12).
// What a format asks of the decks, such as their size or the cards they may hold, isn't the game's to check.
type Format int

const (
	// FormatNoCommander is a game without commanders, constructed or limited: 20 life each (103.4), and no commander damage.
	FormatNoCommander Format = iota + 1
	// FormatCommander is a Commander game (903): 40 life each (103.4c) and one commander per player, whose combat damage makes a player lose at 21 (704.6c, 903.10a).
	FormatCommander
	// FormatBrawl is a Commander game with the Brawl option (903.12a): 25 life each in a two-player game, 30 in a multiplayer game (903.12f), a free first mulligan (903.12g),
	// and no loss to commander damage (903.12h).
	FormatBrawl
)

// ErrNoFormat is returned by NewGame for a configuration whose [Format] isn't one of the constants.
var ErrNoFormat = errors.New("a game needs a format")

// ErrCommandersNotAllowed is returned by NewGame for a commander in a game without commanders.
var ErrCommandersNotAllowed = errors.New("a game of this format has no commanders")

// ErrWrongCommanderCount is returned by NewGame for a player of a Commander or Brawl game who doesn't have exactly one commander.
var ErrWrongCommanderCount = errors.New("a player of this format has one commander")

// startingLife is the life total each of n players starts with (103.4, 103.4c, 103.4d, 903.12f).
func (f Format) startingLife(players int) int {
	switch f {
	case FormatCommander:
		return 40
	case FormatBrawl:
		if players == 2 {
			return 25
		}
		return 30
	case FormatNoCommander:
	}
	return 20
}

// checkFormat returns why the configuration isn't of its format: the format is none the engine knows, or the commanders aren't those the format has (903.3).
// Only one commander a player is allowed for now.
func checkFormat(cfg Config) error {
	switch cfg.Format {
	case FormatNoCommander, FormatCommander, FormatBrawl:
	default:
		return fmt.Errorf("starting a game of format %d: %w", cfg.Format, ErrNoFormat)
	}
	for p, pl := range cfg.Players {
		switch {
		case cfg.Format == FormatNoCommander && len(pl.Commanders) > 0:
			return fmt.Errorf("starting a game: player %d: %w", p, ErrCommandersNotAllowed)
		case cfg.Format != FormatNoCommander && len(pl.Commanders) != 1:
			return fmt.Errorf("starting a game: player %d has %d commanders: %w", p, len(pl.Commanders), ErrWrongCommanderCount)
		}
	}
	return nil
}
