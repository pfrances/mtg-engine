package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// cardViews is the game as its shared state asks it for the views it gives the cards.
type cardViews Game

func (g *cardViews) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *cardViews) ViewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(into, source, you, table)
}
