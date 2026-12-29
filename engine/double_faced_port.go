package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// doubleFacedPort is the game as the turning over of double-faced permanents asks it.
type doubleFacedPort Game

func (g *doubleFacedPort) IsPermanent(id model.ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *doubleFacedPort) Entry(id model.ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}
func (g *doubleFacedPort) Facing(id model.ObjectID) layers.Facing {
	return g.objects.Object(id).Facing
}
func (g *doubleFacedPort) Form(id model.ObjectID) model.Form          { return g.objects.Object(id).Form }
func (g *doubleFacedPort) SetForm(id model.ObjectID, form model.Form) { g.objects.SetForm(id, form) }
func (g *doubleFacedPort) Tick() cardtext.Timestamp                   { return g.layers.Tick() }
func (g *doubleFacedPort) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}
func (g *doubleFacedPort) CountTransformation(id model.ObjectID) { g.objects.CountTransformation(id) }
func (g *doubleFacedPort) Record(e model.Event)                  { g.batch.Record((*batchPort)(g), e) }
func (g *doubleFacedPort) BeginSimultaneous()                    { g.batch.Begin() }
func (g *doubleFacedPort) LayersChanged()                        { g.layers.Changed() }
func (g *doubleFacedPort) EndSimultaneous()                      { g.batch.End((*batchPort)(g)) }
