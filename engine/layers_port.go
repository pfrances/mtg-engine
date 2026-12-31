package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// layersPort is the game as its layers ask it.
type layersPort Game

func (g *layersPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *layersPort) PhasedOut() []model.ObjectID   { return g.world.PhasedOut() }
func (g *layersPort) Emblems() []model.ObjectID     { return g.world.Emblems() }
func (g *layersPort) Count() model.PlayerID         { return g.world.Count() }
func (g *layersPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.world.Graveyard(p)
}
func (g *layersPort) Layered(id model.ObjectID) *layers.Object { return g.world.Layered(id) }
func (g *layersPort) Owner(id model.ObjectID) model.PlayerID   { return g.world.Owner(id) }
func (g *layersPort) EffectCount() int                         { return g.world.EffectCount() }
func (g *layersPort) Effect(i int) *layers.Effect              { return g.world.Effect(i) }
func (g *layersPort) InGame(p model.PlayerID) bool             { return g.world.InGame(p) }
func (g *layersPort) Sampling() (int, func(err error))         { return g.world.Sampling() }
func (g *layersPort) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.world.ObjectIn(id, c, st)
}
func (g *layersPort) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return g.world.Indicates(filter, v, id, c, st)
}
func (g *layersPort) ViewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(into, source, you, table)
}
