package engine

import "mtg-engine/engine/internal/special"

// ErrNoTurnFaceUp is returned when a player turns face up anything but a manifested creature card with a mana cost that they control.
var ErrNoTurnFaceUp = special.ErrNoTurnFaceUp
