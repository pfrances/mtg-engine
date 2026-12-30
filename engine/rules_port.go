package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// rulesPort is the game as the rules in force are read from it.
type rulesPort Game

func (g *rulesPort) StoredEffects() []rules.Effect { return g.world.StoredEffects() }
func (g *rulesPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *rulesPort) Emblems() []model.ObjectID     { return g.world.Emblems() }
func (g *rulesPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *rulesPort) Controller(id model.ObjectID) model.PlayerID    { return g.world.Controller(id) }
func (g *rulesPort) Timestamp(id model.ObjectID) cardtext.Timestamp { return g.world.Timestamp(id) }
func (g *rulesPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *rulesPort) Zone(id model.ObjectID) model.Zone     { return g.world.Zone(id) }
func (g *rulesPort) Object(id model.ObjectID) model.Object { return g.world.Object(id) }
