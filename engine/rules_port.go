package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// rulesPort is the game as the rules in force are read from it.
type rulesPort Game

func (g *rulesPort) ResolutionEffects() []rules.Effect { return g.effects.RulesEffects() }
func (g *rulesPort) Battlefield() []ObjectID           { return g.objects.Battlefield() }
func (g *rulesPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *rulesPort) Controller(id ObjectID) PlayerID          { return (*Game)(g).controller(id) }
func (g *rulesPort) Timestamp(id ObjectID) cardtext.Timestamp { return g.objects.Object(id).Timestamp }

func (g *rulesPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *rulesPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *rulesPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }
