package engine

import (
	"mtg-engine/model"
)

func (g *asks) NoteShown() { g.knowledge.NoteShown(&g.world, g) }

func (g *asks) ShownOnTop(id model.ObjectID) { g.knowledge.ShownOnTop(&g.world, id) }

func (g *asks) Reveal(ids []model.ObjectID) { g.knowledge.Reveal(&g.world, ids) }

func (g *asks) Revealed(id model.ObjectID) bool { return g.knowledge.Revealed(&g.world, id) }

func (g *asks) Reordered(id model.ObjectID) model.ObjectID { return g.knowledge.Reordered(g, id) }

func (g *asks) Look(p model.PlayerID, ids []model.ObjectID) { g.knowledge.Look(p, ids) }

func (g *asks) MayLookAt(p model.PlayerID, id model.ObjectID) bool {
	return g.knowledge.MayLookInExile(p, id)
}

func (g *asks) PutInRandomOrder(cards []model.ObjectID) { g.knowledge.PutInRandomOrder(cards) }

func (g *asks) Shuffled(p model.PlayerID) { g.knowledge.Shuffled(&g.world, p) }

func (g *asks) Arranged(owner model.PlayerID, cards []model.ObjectID) {
	g.knowledge.Arranged(owner, cards)
}

func (g *asks) KnownMoved(was, now model.ObjectID) {
	g.knowledge.Moved(&g.world, g, was, now)
}
