package engine

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) name(id model.ObjectID) string {
	if !g.objects.Known(id) {
		return ""
	}
	return g.characteristics(id).Name
}

// characteristics returns the object's characteristics, the only way the engine reads them ([layers.Layers.Characteristics]).
func (g *Game) characteristics(id model.ObjectID) layers.Characteristics {
	return g.layers.Characteristics((*layersPort)(g), id)
}

// characteristicsIn returns the characteristics the object has in the state, or would have ([layers.Layers.CharacteristicsIn]).
func (g *Game) characteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return g.layers.CharacteristicsIn((*layersPort)(g), id, st)
}

// controller returns the player who controls the object (108.4), the only way the engine reads it ([layers.Layers.Controller]).
func (g *Game) controller(id model.ObjectID) model.PlayerID {
	return g.layers.Controller((*layersPort)(g), id)
}

// controllerPhasedOutToo is [Game.controller], but for a phased-out permanent the player it would phase in under (702.26d).
func (g *Game) controllerPhasedOutToo(id model.ObjectID) model.PlayerID {
	if obj := g.objects.Object(id); obj.Zone == objects.ZonePhasedOut && !obj.CeasedToExist { // one that has ceased to exist keeps the controller it last had (608.2h)
		return g.layers.PhasedOutController((*layersPort)(g), id)
	}
	return g.controller(id)
}

// IsGoaded reports whether the object is goaded (701.15b); false for an ID no object has had, and for what isn't a permanent.
// Goaded is a designation only a permanent has, given by the rules in force that cover it.
func (g *Game) IsGoaded(id model.ObjectID) bool {
	if g.objects.Permanent(id) == nil {
		return false
	}
	g.tellingGoaded = true
	defer func() { g.tellingGoaded = false }()
	o := rules.Lazy((*rulesPort)(g), id)
	return slices.ContainsFunc(rules.InForce[model.Goaded]((*rulesPort)(g)), func(r rules.Rule[model.Goaded]) bool { return o.CoveredBy(r.View, r.Scope) })
}

// label returns the object's name for an error message, or its ID if no object has it.
func label(g *Game, id model.ObjectID) string {
	if !g.objects.Exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.name(id)
}
