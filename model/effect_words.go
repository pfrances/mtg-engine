package model

// ModeLimit is how often each mode of an ability of an object can be chosen.
type ModeLimit int

const (
	ModeLimitNone        ModeLimit = iota
	ModeLimitOncePerTurn           // "choose one that hasn't been chosen this turn"
	ModeLimitOnce                  // "choose one that hasn't been chosen"
)
