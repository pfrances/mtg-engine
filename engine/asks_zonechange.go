package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

func (g *asks) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll(&g.world, g, ms)
}

func (g *asks) ReturnWhatLeftUntil() { zonechange.ReturnWhatLeftUntil(&g.world, g) }
