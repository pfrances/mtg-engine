package engine

import (
	"math/rand/v2"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// libraryPort is the game as the drawing, arranging, searching and shuffling of libraries ask it.
type libraryPort Game

func (g *libraryPort) LibraryOf(p PlayerID) []ObjectID { return g.objects.Library(p) }
func (g *libraryPort) HandOf(p PlayerID) []ObjectID    { return g.objects.Hand(p) }
func (g *libraryPort) IsPlayer(p PlayerID) bool        { return g.players.IsPlayer(p) }
func (g *libraryPort) NoteDrawFromEmpty(p PlayerID)    { g.players.NoteDrawFromEmpty(p) }
func (g *libraryPort) Random() *rand.Rand              { return g.rng }
func (g *libraryPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}
func (g *libraryPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *libraryPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}

func (g *libraryPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *libraryPort) MaximumHandSize(p PlayerID) model.HandSize {
	return g.effects.maximumHandSize((*effectsPort)(g), p)
}

func (g *libraryPort) BeginSimultaneous() { g.batch.begin() }
func (g *libraryPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }
