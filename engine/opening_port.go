package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// openingPort is the game as its opening asks it.
type openingPort Game

func (g *openingPort) Count() model.PlayerID { return g.players.Count() }
func (g *openingPort) Format() model.Format  { return g.format }

func (g *openingPort) Lookup(name string) (*cardtext.Entry, bool) { return g.catalog.lookup(name) }
func (g *openingPort) NewCard(def *cardtext.Entry, owner model.PlayerID, commander bool) model.CardID {
	return g.objects.NewCard(def, owner, commander)
}

func (g *openingPort) PutCard(c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID {
	return zonechange.PutCard((*zoneChangesPort)(g), c, to, controller)
}

func (g *openingPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}

func (g *openingPort) HandOf(p model.PlayerID) []model.ObjectID { return g.objects.Hand(p) }
func (g *openingPort) Draw(p model.PlayerID)                    { libraries.Draw((*librariesPort)(g), p, nil) }
func (g *openingPort) Shuffle(p model.PlayerID)                 { libraries.Shuffle((*librariesPort)(g), p) }
func (g *openingPort) PutUnderLibrary(ordered []model.ObjectID) {
	libraries.PutInOrder((*librariesPort)(g), ordered, model.LibraryPositionBottom)
}

func (g *openingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
