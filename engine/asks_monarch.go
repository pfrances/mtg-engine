package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

func (g *asks) PassMonarch() { g.monarch.Pass((*monarchPort)(g)) }

func (g *asks) MonarchAbilities() (model.PlayerID, []model.TriggeredAbility) {
	return g.monarch.Abilities()
}

func (g *asks) OpponentBecameMonarchSince(p model.PlayerID, at cardtext.Timestamp) bool {
	return g.monarch.OpponentBecameSince(p, at)
}
