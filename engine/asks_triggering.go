package engine

import (
	"mtg-engine/model"
)

func (g *asks) CollectTriggered(events []model.Event) {
	g.triggers.CollectTriggered(&g.world, g, events)
}

func (g *asks) LookBackAtPermanents() { g.triggers.LookBackAtPermanents(&g.world) }

func (g *asks) ExiledAfterwards(permanents []model.ObjectID) {
	g.triggers.ExiledAfterwards(permanents)
}

func (g *asks) CollectStateTriggers() {
	g.triggers.CollectStateTriggers(&g.world, g)
}
