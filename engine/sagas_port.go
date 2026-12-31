package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// sagasPort is the game as its Sagas ask it.
type sagasPort Game

func (g *sagasPort) Battlefield() []model.ObjectID               { return g.world.Battlefield() }
func (g *sagasPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *sagasPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *sagasPort) PutCounters(ps []model.ProposedCounters) {
	counters.PutAll(&g.world, (*asks)(g), ps)
}
