package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

func (g *asks) OpponentBecameMonarchSince(p model.PlayerID, at cardtext.Timestamp) bool {
	return g.monarch.OpponentBecameSince(p, at)
}
