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
func (g *rulesPort) Battlefield() []model.ObjectID     { return g.objects.Battlefield() }
func (g *rulesPort) Emblems() []model.ObjectID         { return g.objects.Emblems() }
func (g *rulesPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *rulesPort) Controller(id model.ObjectID) model.PlayerID { return (*Game)(g).controller(id) }
func (g *rulesPort) Timestamp(id model.ObjectID) cardtext.Timestamp {
	return g.objects.Object(id).Timestamp
}

func (g *rulesPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *rulesPort) Zone(id model.ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *rulesPort) Object(id model.ObjectID) model.Object { return (*Game)(g).objectOf(id) }
