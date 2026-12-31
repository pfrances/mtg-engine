package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// attachingPort is the game as the attaching of Auras and Equipment asks it.
type attachingPort Game

func (g *attachingPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *attachingPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.world.Objects.Object(id).AttachedTo
}
func (g *attachingPort) Battlefield() []model.ObjectID     { return g.world.Battlefield() }
func (g *attachingPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *attachingPort) State(id model.ObjectID) layers.ObjectState {
	return g.world.Objects.Object(id).ObjectState
}

func (g *attachingPort) AlternativeCost(id model.ObjectID) model.AlternativeCostKind {
	return g.world.Objects.Object(id).Cast().AlternativeCost
}
func (g *attachingPort) SetAttachedTo(id, to model.ObjectID) { g.world.Objects.SetAttachedTo(id, to) }
func (g *attachingPort) EndBestow(id model.ObjectID)         { g.world.Objects.EndBestow(id) }
func (g *attachingPort) Tick() cardtext.Timestamp            { return g.world.Layers.Tick() }
func (g *attachingPort) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) {
	g.world.Objects.SetTimestamp(id, at)
}

func (g *attachingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *attachingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}

func (g *attachingPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *attachingPort) Matcher(source model.ObjectID, st layers.ObjectState) layers.Matcher {
	return (*attachingView)((*Game)(g).viewAs(source, st, st.Controller, 0))
}

func (g *attachingPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *attachingPort) EndSimultaneous()   { g.world.End((*asks)(g)) }
func (g *attachingPort) LayersChanged()     { g.world.Layers.Changed() }
func (g *attachingPort) Before() *replacement.Before {
	return replacement.BeforeEvent((*replacementPort)(g))
}
func (g *attachingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
func (g *attachingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move(&g.world, (*asks)(g), m)
}

// attachingView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachingView view

func (v *attachingView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}
