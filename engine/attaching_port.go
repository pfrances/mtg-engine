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

func (g *attachingPort) IsPermanent(id model.ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *attachingPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.objects.Object(id).AttachedTo
}
func (g *attachingPort) Battlefield() []model.ObjectID     { return g.objects.Battlefield() }
func (g *attachingPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *attachingPort) State(id model.ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}

func (g *attachingPort) AlternativeCost(id model.ObjectID) model.AlternativeCostKind {
	return g.objects.Object(id).Cast().AlternativeCost
}
func (g *attachingPort) SetAttachedTo(id, to model.ObjectID) { g.objects.SetAttachedTo(id, to) }
func (g *attachingPort) EndBestow(id model.ObjectID)         { g.objects.EndBestow(id) }
func (g *attachingPort) Tick() cardtext.Timestamp            { return g.layers.Tick() }
func (g *attachingPort) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}

func (g *attachingPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *attachingPort) Types(id model.ObjectID) model.TypeSet {
	return (*Game)(g).characteristics(id).Types
}
func (g *attachingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *attachingPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *attachingPort) Matcher(source model.ObjectID, you model.PlayerID) attaching.EnchantMatcher {
	return (*attachingView)((*Game)(g).view(source, you))
}

func (g *attachingPort) BeginSimultaneous() { g.batch.Begin() }
func (g *attachingPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }
func (g *attachingPort) LayersChanged()     { g.layers.Changed() }
func (g *attachingPort) Before() *replacement.Before {
	return replacement.BeforeEvent((*replacementPort)(g))
}
func (g *attachingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *attachingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

// attachingView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachingView view

func (v *attachingView) AllowsEnchanting(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}
