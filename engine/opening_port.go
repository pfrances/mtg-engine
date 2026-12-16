package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// openingPort is the game as its opening asks it.
type openingPort Game

func (g *openingPort) Count() PlayerID { return g.players.Count() }
func (g *openingPort) Format() Format  { return g.format }

func (g *openingPort) Lookup(name string) (*cardtext.Entry, bool) { return g.catalog.lookup(name) }
func (g *openingPort) NewCard(def *cardtext.Entry, owner PlayerID, commander bool) CardID {
	return g.zoneChanges.newCard((*zoneChangesPort)(g), def, owner, commander)
}

func (g *openingPort) PutCard(c CardID, to zone, controller PlayerID) ObjectID {
	return g.zoneChanges.putCard((*zoneChangesPort)(g), c, to, controller)
}

func (g *openingPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}

func (g *openingPort) HandOf(p PlayerID) []ObjectID { return g.objects.Hand(p) }
func (g *openingPort) Draw(p PlayerID)              { g.library.draw((*libraryPort)(g), p) }
func (g *openingPort) Shuffle(p PlayerID)           { g.library.shuffle((*libraryPort)(g), p) }
func (g *openingPort) PutUnderLibrary(ordered []ObjectID) {
	g.library.putInOrder((*libraryPort)(g), ordered, true)
}

func (g *openingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
