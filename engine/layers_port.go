package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// layersPort is the game as its layers ask it.
type layersPort Game

func (g *layersPort) Battlefield() []ObjectID           { return g.objects.Battlefield() }
func (g *layersPort) PhasedOut() []ObjectID             { return g.objects.PhasedOut() }
func (g *layersPort) Object(id ObjectID) *layers.Object { return &g.objects.Object(id).Object }
func (g *layersPort) Owner(id ObjectID) PlayerID        { return g.objects.Owner(id) }
func (g *layersPort) EffectCount() int                  { return g.effects.Count() }
func (g *layersPort) Effect(i int) *layers.Effect       { return g.effects.Layered(i) }
func (g *layersPort) InGame(p PlayerID) bool            { return g.players.InGame(p) }
func (g *layersPort) Checks() (int, func(err error))    { return g.checks.RecomputeEvery, g.checks.Report }

func (g *layersPort) ObjectIn(id ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.ObjectIn(id, c, st)
}

func (g *layersPort) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return g.objects.Indicates(filter, v, id, c, st)
}

func (g *layersPort) View(v model.View, source ObjectID, you PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(v, source, you, table)
}
