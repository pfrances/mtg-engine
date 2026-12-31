package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// doubleFacedPort is the game as the turning over of double-faced permanents asks it.
type doubleFacedPort Game

func (g *doubleFacedPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *doubleFacedPort) Entry(id model.ObjectID) *cardtext.Entry {
	return g.world.Objects.Entry(id)
}
func (g *doubleFacedPort) Facing(id model.ObjectID) layers.Facing {
	return g.world.Objects.Object(id).Facing
}
func (g *doubleFacedPort) Form(id model.ObjectID) model.Form { return g.world.Objects.Object(id).Form }
func (g *doubleFacedPort) SetForm(id model.ObjectID, form model.Form) {
	g.world.Objects.SetForm(id, form)
}
func (g *doubleFacedPort) Tick() cardtext.Timestamp { return g.world.Layers.Tick() }
func (g *doubleFacedPort) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) {
	g.world.Objects.SetTimestamp(id, at)
}
func (g *doubleFacedPort) CountTransformation(id model.ObjectID) {
	g.world.Objects.CountTransformation(id)
}
func (g *doubleFacedPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }
func (g *doubleFacedPort) BeginSimultaneous()   { g.world.Batch.Begin() }
func (g *doubleFacedPort) LayersChanged()       { g.world.Layers.Changed() }
func (g *doubleFacedPort) EndSimultaneous()     { g.world.End((*asks)(g)) }
