package engine

import (
	"mtg-engine/model"
)

func (g *asks) CollectTriggered(events []model.Event) {
	g.triggers.CollectTriggered((*triggersPort)(g), events)
}

func (g *asks) CollectStateTriggers() {
	g.triggers.CollectStateTriggers((*triggersPort)(g))
}
