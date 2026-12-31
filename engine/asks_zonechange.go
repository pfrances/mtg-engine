package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

func (g *asks) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility(&g.world, source, ability, controller)
}

func (g *asks) RemoveObject(id model.ObjectID) { zonechange.RemoveObject(&g.world, g, id) }

func (g *asks) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll(&g.world, g, ms)
}

func (g *asks) ReturnWhatLeftUntil() { zonechange.ReturnWhatLeftUntil(&g.world, g) }
