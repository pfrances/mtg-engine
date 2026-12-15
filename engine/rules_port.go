package engine

import "mtg-engine/model"

// rulesPort is the game as the rules in force are read from it.
type rulesPort Game

func (g *rulesPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *rulesPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *rulesPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }
