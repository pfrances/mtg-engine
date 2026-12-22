package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/model"
)

// batchPort is the game as its batch of events asks it.
type batchPort Game

func (g *batchPort) Unwinding() bool { return g.driver.stopping }
func (g *batchPort) CollectTriggered(events []model.Event) {
	g.triggers.collectTriggered((*triggersPort)(g), events)
}
func (g *batchPort) UnattachFrom(hosts []ObjectID) {
	attaching.UnattachFrom((*attachingPort)(g), hosts)
}
func (g *batchPort) Unsettled() bool { return g.settling.isUnsettled(g.layers.Changes()) }
func (g *batchPort) Settle()         { g.settling.settle((*settlingPort)(g)) }
