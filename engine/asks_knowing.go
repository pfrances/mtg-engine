package engine

import (
	"mtg-engine/model"
)

func (g *asks) ShownOnTop(id model.ObjectID) { rememberShown((*Game)(g), id) }

func (g *asks) Arranged(owner model.PlayerID, cards []model.ObjectID) {
	g.knowledge.Arranged(owner, cards)
}

func (g *asks) KnownMoved(was, now model.ObjectID) {
	g.knowledge.Moved((*knowingPort)(g), was, now)
}
