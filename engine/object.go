package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id ObjectID) string {
	if !g.objects.Known(id) {
		return ""
	}
	return g.characteristics(id).Name
}

// Power returns the object's power (208.1), counters included (122.1a); an object that has ceased to exist keeps the power it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Power(id ObjectID) int {
	if !g.objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Power
}

// Toughness returns the object's toughness (208.1), counters included (122.1a); an object that has ceased to exist keeps the toughness it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Toughness(id ObjectID) int {
	if !g.objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Toughness
}

// Controller returns the player who controls the object (108.4); an object that has ceased to exist keeps the controller it last had.
// ok is false for an ID no object has had.
func (g *Game) Controller(id ObjectID) (p PlayerID, ok bool) {
	if !g.objects.Known(id) {
		return 0, false
	}
	return g.controller(id), true
}

// characteristics returns the object's characteristics, the only way the engine reads them ([layers.Layers.Characteristics]).
func (g *Game) characteristics(id ObjectID) layers.Characteristics {
	return g.layers.Characteristics((*layerInput)(g), id)
}

// characteristicsIn returns the characteristics the object has in the state, or would have ([layers.Layers.CharacteristicsIn]).
func (g *Game) characteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return g.layers.CharacteristicsIn((*layerInput)(g), id, st)
}

// controller returns the player who controls the object (108.4), the only way the engine reads it ([layers.Layers.Controller]).
func (g *Game) controller(id ObjectID) PlayerID { return g.layers.Controller((*layerInput)(g), id) }

// IsGoaded reports whether the object is goaded (701.15b); false for an ID no object has had.
// The designation of an object that has changed zones is dropped as the batch closes (400.7), so the object itself is asked about.
func (g *Game) IsGoaded(id ObjectID) bool {
	return g.effects.isGoaded((*effectsPort)(g), id)
}

// hasKeyword reports whether the object has the keyword ability (702).
func (g *Game) hasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layerInput)(g), id, k)
}

// totalToxic returns the total toxic value of the object (702.164b).
func (g *Game) totalToxic(id ObjectID) int {
	c := g.characteristics(id)
	return c.TotalToxic()
}

// colorsOf returns the colors of the object (105.2): of a spell, or of the source of an ability.
func (g *Game) colorsOf(id ObjectID) model.Colors {
	return g.objectWith(id, g.characteristics(id)).Colors()
}

// isCreature reports whether the object is a creature (302).
func (g *Game) isCreature(id ObjectID) bool { return g.characteristics(id).Types.Has(CardTypeCreature) }

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *objects.Object {
	if perm := g.objects.Permanent(id); perm != nil && g.controller(id) == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.objects.Battlefield() {
		if g.controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
