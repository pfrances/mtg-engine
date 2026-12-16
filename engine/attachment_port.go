package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// attachmentPort is the game as the attaching of Auras and Equipment asks it.
type attachmentPort Game

func (g *attachmentPort) IsPermanent(id ObjectID) bool    { return g.objects.Permanent(id) != nil }
func (g *attachmentPort) AttachedTo(id ObjectID) ObjectID { return g.objects.Object(id).AttachedTo }
func (g *attachmentPort) Battlefield() []ObjectID         { return g.objects.Battlefield() }
func (g *attachmentPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *attachmentPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}

func (g *attachmentPort) AlternativeCost(id ObjectID) model.AlternativeCostKind {
	return g.objects.Object(id).Cast().AlternativeCost
}
func (g *attachmentPort) SetAttachedTo(id, to ObjectID) { g.objects.SetAttachedTo(id, to) }
func (g *attachmentPort) EndBestow(id ObjectID)         { g.objects.EndBestow(id) }
func (g *attachmentPort) Tick() cardtext.Timestamp      { return g.layers.Tick() }
func (g *attachmentPort) SetTimestamp(id ObjectID, at cardtext.Timestamp) {
	g.objects.SetTimestamp(id, at)
}

func (g *attachmentPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *attachmentPort) Types(id ObjectID) TypeSet       { return (*Game)(g).characteristics(id).Types }
func (g *attachmentPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *attachmentPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *attachmentPort) Matcher(source ObjectID, you PlayerID) enchantMatcher {
	return (*attachmentView)((*Game)(g).view(source, you))
}

func (g *attachmentPort) ChangingLayers() func() {
	return g.settling.changingLayers((*settlingPort)(g))
}
func (g *attachmentPort) Before() *replacement.Before {
	return replacement.BeforeEvent((*replacementPort)(g))
}
func (g *attachmentPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *attachmentPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

// attachmentView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachmentView view

func (v *attachmentView) AllowsEnchanting(f *ObjectFilter, id ObjectID) bool {
	return (*view)(v).matches(f, id)
}
