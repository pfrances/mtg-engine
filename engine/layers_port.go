package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// layersPort is the game as its layers ask it.
type layersPort Game

func (g *layersPort) Battlefield() []model.ObjectID { return g.objects.Battlefield() }
func (g *layersPort) PhasedOut() []model.ObjectID   { return g.objects.PhasedOut() }
func (g *layersPort) Emblems() []model.ObjectID     { return g.objects.Emblems() }
func (g *layersPort) Count() model.PlayerID         { return g.players.Count() }
func (g *layersPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.objects.Graveyard(p)
}
func (g *layersPort) Layered(id model.ObjectID) *layers.Object { return &g.objects.Object(id).Object }
func (g *layersPort) Owner(id model.ObjectID) model.PlayerID   { return g.objects.Owner(id) }
func (g *layersPort) EffectCount() int                         { return g.effects.Count() }
func (g *layersPort) Effect(i int) *layers.Effect              { return g.effects.Layered(i) }
func (g *layersPort) InGame(p model.PlayerID) bool             { return g.players.InGame(p) }
func (g *layersPort) Checks() (int, func(err error))           { return g.checks.RecomputeEvery, g.checks.Report }

func (g *layersPort) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.ObjectIn(id, c, st)
}

func (g *layersPort) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return g.objects.Indicates(filter, v, id, c, st)
}

func (g *layersPort) ViewOfTable(v model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(v, source, you, table)
}
