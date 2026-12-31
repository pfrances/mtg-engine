package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/model"
)

func (g *asks) ResolvingSight(id model.ObjectID) resolving.Sight {
	return (*targetingView)((*Game)(g).viewOf(id))
}

// Resolution returns the resolution of the spell or ability, which its instructions are followed in (608.2c).
func (g *asks) Resolution(id model.ObjectID) resolving.Resolution {
	return &resolution{view: *(*Game)(g).viewOf(id), object: id}
}

func (g *asks) ViewEntering(source model.ObjectID, you model.PlayerID, entering *layers.Row) model.View {
	return &view{g: (*Game)(g), source: source, you: you, asIf: entering}
}

func (g *asks) Replacing(source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) model.Replacing {
	return newApplying((*Game)(g), source, you, affected, entering)
}
