package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// viewerPort is the game as its shared state asks it for the cards' views.
type viewerPort Game

func (g *viewerPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *viewerPort) ViewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(into, source, you, table)
}
