package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

func (g *asks) ViewEntering(source model.ObjectID, you model.PlayerID, entering *layers.Row) model.View {
	return &view{g: (*Game)(g), source: source, you: you, asIf: entering}
}

func (g *asks) Replacing(source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) model.Replacing {
	return newApplying((*Game)(g), source, you, affected, entering)
}
