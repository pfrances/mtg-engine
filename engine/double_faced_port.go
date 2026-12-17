package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// doubleFacedPort is the game as the turning over of double-faced permanents asks it.
type doubleFacedPort Game

func (g *doubleFacedPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *doubleFacedPort) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}
func (g *doubleFacedPort) Form(id ObjectID) model.Form          { return g.objects.Object(id).Form }
func (g *doubleFacedPort) SetForm(id ObjectID, form model.Form) { g.objects.SetForm(id, form) }
func (g *doubleFacedPort) Tick() cardtext.Timestamp             { return g.layers.Tick() }
func (g *doubleFacedPort) SetTimestamp(id ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}
func (g *doubleFacedPort) CountTransformation(id ObjectID) { g.objects.CountTransformation(id) }
func (g *doubleFacedPort) Record(e model.Event)            { g.batch.record((*batchPort)(g), e) }
func (g *doubleFacedPort) BeginSimultaneous()              { g.batch.begin() }
func (g *doubleFacedPort) LayersChanged()                  { g.settling.layersChanged((*settlingPort)(g)) }
func (g *doubleFacedPort) EndSimultaneous()                { g.batch.end((*batchPort)(g)) }
