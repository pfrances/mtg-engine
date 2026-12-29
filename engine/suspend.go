package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/model"
)

// ErrNoSuspend is returned when a player suspends a card that isn't in their hand with suspend.
var ErrNoSuspend = activating.ErrNoSuspend

// Suspend has player p, who has priority, exile the card from their hand with its time counters by paying its suspend cost, a special action (116.2f, 702.62a).
func (g *Game) Suspend(p model.PlayerID, id model.ObjectID) error {
	return g.act(func(g *Game) error { return activating.Suspend((*activatingPort)(g), p, id) })
}
