package engine

import (
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/model"
)

func (g *asks) Draw(p model.PlayerID) { libraries.Draw(&g.world, g, p, nil) }

func (g *asks) Shuffle(p model.PlayerID) { libraries.Shuffle(&g.world, g, p) }

func (g *asks) ArrangeTop(p model.PlayerID, ids []model.ObjectID) {
	libraries.ArrangeTop(&g.world, g, p, ids)
}

func (g *asks) PutUnderLibrary(ordered []model.ObjectID) {
	libraries.PutInOrder(&g.world, g, ordered, model.LibraryPositionBottom)
}
