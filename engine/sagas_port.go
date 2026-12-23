package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// sagasPort is the game as its Sagas ask it.
type sagasPort Game

func (g *sagasPort) Battlefield() []model.ObjectID { return g.objects.Battlefield() }
func (g *sagasPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *sagasPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *sagasPort) PutCounters(ps []model.ProposedCounters) {
	counters.PutAll((*countersPort)(g), ps)
}
