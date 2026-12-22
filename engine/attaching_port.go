package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// attachingPort is the game as the attaching of Auras and Equipment asks it.
type attachingPort Game

func (g *attachingPort) IsPermanent(id ObjectID) bool    { return g.objects.Permanent(id) != nil }
func (g *attachingPort) AttachedTo(id ObjectID) ObjectID { return g.objects.Object(id).AttachedTo }
func (g *attachingPort) Battlefield() []ObjectID         { return g.objects.Battlefield() }
func (g *attachingPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *attachingPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}

func (g *attachingPort) AlternativeCost(id ObjectID) model.AlternativeCostKind {
	return g.objects.Object(id).Cast().AlternativeCost
}
func (g *attachingPort) SetAttachedTo(id, to ObjectID) { g.objects.SetAttachedTo(id, to) }
func (g *attachingPort) EndBestow(id ObjectID)         { g.objects.EndBestow(id) }
func (g *attachingPort) Tick() cardtext.Timestamp      { return g.layers.Tick() }
func (g *attachingPort) SetTimestamp(id ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}

func (g *attachingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *attachingPort) Types(id ObjectID) TypeSet       { return (*Game)(g).characteristics(id).Types }
func (g *attachingPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *attachingPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *attachingPort) Matcher(source ObjectID, you PlayerID) attaching.EnchantMatcher {
	return (*attachingView)((*Game)(g).view(source, you))
}

func (g *attachingPort) BeginSimultaneous() { g.batch.begin() }
func (g *attachingPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }
func (g *attachingPort) LayersChanged()     { g.layers.Changed() }
func (g *attachingPort) Before() *replacement.Before {
	return replacement.BeforeEvent((*replacementPort)(g))
}
func (g *attachingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *attachingPort) Move(m objects.ZoneMove) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

// attachingView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachingView view

func (v *attachingView) AllowsEnchanting(f *ObjectFilter, id ObjectID) bool {
	return (*view)(v).matches(f, id)
}
