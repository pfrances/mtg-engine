package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// knowingPort is the game as what its players know (engine/internal/knowing) asks it.
type knowingPort Game

func (g *knowingPort) Zone(id model.ObjectID) model.Zone      { return g.objects.Object(id).Zone }
func (g *knowingPort) Owner(id model.ObjectID) model.PlayerID { return g.objects.Owner(id) }
func (g *knowingPort) Exists(id model.ObjectID) bool          { return g.objects.Exists(id) }
func (g *knowingPort) ExiledFaceDown(id model.ObjectID) bool {
	return g.objects.Object(id).Facing == layers.ExiledFaceDown
}
func (g *knowingPort) Count() model.PlayerID             { return g.players.Count() }
func (g *knowingPort) CardName(id model.ObjectID) string { return g.objects.Entry(id).Name }
