package engine

import "mtg-engine/engine/internal/special"

// ErrNoSuspend is returned when a player suspends a card that isn't in their hand with suspend.
var ErrNoSuspend = special.ErrNoSuspend
