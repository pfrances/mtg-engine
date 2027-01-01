package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

func (g *asks) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility(&g.world, source, ability, controller)
}

func (g *asks) PutCard(c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID {
	return zonechange.PutCard(&g.world, c, to, controller)
}

func (g *asks) RemoveObject(id model.ObjectID) { zonechange.RemoveObject(&g.world, g, id) }

func (g *asks) Move(m objects.ZoneChange) model.LeftZone { return zonechange.Move(&g.world, g, m) }

func (g *asks) KnowTogether(ids []model.ObjectID) { zonechange.KnowTogether(&g.world, g, ids) }

func (g *asks) Renew(id model.ObjectID) model.ObjectID { return zonechange.Renew(&g.world, g, id) }

func (g *asks) MoveOrCease(ids []model.ObjectID, to model.Zone, can func(model.ObjectID) bool) []model.LeftZone {
	return zonechange.MoveOrCease(&g.world, g, ids, to, can)
}

func (g *asks) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll(&g.world, g, ms)
}

func (g *asks) ReturnWhatLeftUntil() { zonechange.ReturnWhatLeftUntil(&g.world, g) }

func (g *asks) ReturnToHand(ids ...model.ObjectID) {
	zonechange.MoveOrCease(&g.world, g, ids, model.ZoneHand, func(model.ObjectID) bool { return true })
}

func (g *asks) ExileStack() { zonechange.ExileStack(&g.world, g) }
