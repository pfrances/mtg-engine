package engine

import (
	"math/rand/v2"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// librariesPort is the game as the drawing, arranging, searching and shuffling of libraries ask it.
type librariesPort Game

func (g *librariesPort) LibraryOf(p model.PlayerID) []model.ObjectID { return g.objects.Library(p) }
func (g *librariesPort) LibraryCards(p model.PlayerID) []model.ObjectID {
	return g.objects.LibraryCards(p)
}
func (g *librariesPort) IsPlayer(p model.PlayerID) bool              { return g.players.IsPlayer(p) }
func (g *librariesPort) NoteDrawFromEmpty(p model.PlayerID)          { g.players.NoteDrawFromEmpty(p) }
func (g *librariesPort) Random() *rand.Rand                          { return g.rng }
func (g *librariesPort) Shuffled(p model.PlayerID)                   { g.knowledge.Shuffled((*knowingPort)(g), p) }
func (g *librariesPort) PutInRandomOrder(cards []model.ObjectID)     { g.knowledge.PutInRandomOrder(cards) }
func (g *librariesPort) Look(p model.PlayerID, ids []model.ObjectID) { g.knowledge.Look(p, ids) }
func (g *librariesPort) Reveal(ids []model.ObjectID)                 { g.knowledge.Reveal((*knowingPort)(g), ids) }
func (g *librariesPort) DrewCard(p model.PlayerID) int               { return g.players.DrewCard(p) }
func (g *librariesPort) FirstOfDrawStep(p model.PlayerID) bool {
	return g.turn.Step() == model.StepDraw && g.turn.Active() == p && !g.players.DrewInStep(p)
}
func (g *librariesPort) ReplaceDraw(e model.ProposedDraw, had replacement.Opportunities) (model.ProposedDraw, replacement.Opportunities) {
	return replacement.Draw((*replacementPort)(g), e, had)
}
func (g *librariesPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }
func (g *librariesPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}
func (g *librariesPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
func (g *librariesPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}

func (g *librariesPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
