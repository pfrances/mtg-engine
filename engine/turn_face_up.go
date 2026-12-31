package engine

import "mtg-engine/engine/internal/special"

// ErrNoTurnFaceUp is returned when a player turns face up anything but a face-down permanent they control that the action can turn face up:
// by its mana cost, a manifested creature card with one; by morph, a permanent that would have morph face up.
var ErrNoTurnFaceUp = special.ErrNoTurnFaceUp
