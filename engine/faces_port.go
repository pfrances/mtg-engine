package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// facesPort is the game as the turning over of double-faced permanents asks it.
type facesPort Game

func (g *facesPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *facesPort) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}
func (g *facesPort) Form(id ObjectID) model.Form          { return g.objects.Object(id).Form }
func (g *facesPort) SetForm(id ObjectID, form model.Form) { g.objects.SetForm(id, form) }
func (g *facesPort) Tick() cardtext.Timestamp             { return g.layers.Tick() }
func (g *facesPort) SetTimestamp(id ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}
func (g *facesPort) CountTransformation(id ObjectID) { g.objects.CountTransformation(id) }
func (g *facesPort) Record(e model.Event)            { g.batch.record((*batchPort)(g), e) }
func (g *facesPort) BeginSimultaneous()              { g.batch.begin() }
func (g *facesPort) LayersChanged()                  { g.settling.layersChanged((*settlingPort)(g)) }
func (g *facesPort) EndSimultaneous()                { g.batch.end((*batchPort)(g)) }
