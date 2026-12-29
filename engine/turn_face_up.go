package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/model"
)

// ErrNoTurnFaceUp is returned when a player turns face up anything but a manifested creature card with a mana cost that they control.
var ErrNoTurnFaceUp = activating.ErrNoTurnFaceUp

// TurnFaceUp has player p, who has priority, turn their face-down permanent face up by paying what that takes, a special action (116.2b, 701.40b).
func (g *Game) TurnFaceUp(p model.PlayerID, id model.ObjectID) error {
	return g.act(func(g *Game) error { return activating.TurnFaceUp((*activatingPort)(g), p, id) })
}
