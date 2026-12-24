package engine

import (
	"mtg-engine/engine/internal/rules"
)

// ErrIllegalX is returned when a player announces a negative value for X (107.3a), which can't be paid (107.1b),
// or a value other than 0 for a spell or ability without X in its cost (107.3).
var ErrIllegalX = rules.ErrIllegalX
