package engine

// Format is the kind of game, as far as the rules of the game itself differ: whether it has commanders, and which of the Commander options it uses (903.12).
// What a format asks of the decks, such as their size or the cards they may hold, isn't the game's to check.
type Format int

const (
	// FormatNoCommander is a game without commanders, constructed or limited: 20 life each (103.4), and no commander damage.
	FormatNoCommander Format = iota + 1
	// FormatCommander is a Commander game (903): 40 life each (103.4c) and one commander per player, or two when a partner ability allows it (702.124a), whose combat damage makes a player lose at 21 (704.6c, 903.10a).
	FormatCommander
	// FormatBrawl is a Commander game with the Brawl option (903.12a): 25 life each in a two-player game, 30 in a multiplayer game (903.12f), a free first mulligan (903.12g),
	// and no loss to commander damage (903.12h).
	FormatBrawl
)

// known reports whether the format is one of the constants.
func (f Format) known() bool {
	switch f {
	case FormatNoCommander, FormatCommander, FormatBrawl:
		return true
	}
	return false
}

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
