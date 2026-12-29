package engine

import "mtg-engine/engine/internal/activating"

// ErrNoSuspend is returned when a player suspends a card that isn't in their hand with suspend.
var ErrNoSuspend = activating.ErrNoSuspend
