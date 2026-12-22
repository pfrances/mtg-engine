package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// triggersPort is the game as its triggered abilities ask it.
type triggersPort Game

func (g *triggersPort) ChecksCards() bool       { return g.checks.Cards }
func (g *triggersPort) Name(id ObjectID) string { return (*Game)(g).Name(id) }
func (g *triggersPort) Report(err error)        { g.checks.Report(err) }

func (g *triggersPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *triggersPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *triggersPort) CardTriggers(id ObjectID) (model.ZoneSet, model.EventKinds) {
	return g.objects.CardTriggers(id)
}
func (g *triggersPort) LastKnown(id ObjectID) *layers.Characteristics {
	return g.objects.Object(id).LastKnown
}

func (g *triggersPort) Table() []layers.Row { return g.layers.Table((*layersPort)(g), nil) }
func (g *triggersPort) IDs() ObjectID       { return g.objects.IDs() }
func (g *triggersPort) TriggerKinds(z model.Zone) model.EventKinds {
	return g.objects.TriggerKinds(z)
}
func (g *triggersPort) GrantedTriggers() model.EventKinds {
	return g.layers.Summary((*layersPort)(g)).GrantedTriggers
}
func (g *triggersPort) Count() PlayerID { return g.players.Count() }
func (g *triggersPort) Listed(z model.Zone, owner PlayerID) []ObjectID {
	return g.objects.Listed(z, owner)
}
func (g *triggersPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.sources) }

func (g *triggersPort) Abilities(id ObjectID) []cardtext.Held {
	return (*Game)(g).characteristics(id).Abilities
}
func (g *triggersPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }

func (g *triggersPort) XOf(id ObjectID) int { return g.objects.Object(id).Cast().X }
func (g *triggersPort) PutAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
	return g.zoneChanges.putAbility((*zoneChangesPort)(g), source, ability, controller)
}
func (g *triggersPort) SetTriggered(id ObjectID, t *model.Triggering, x int) {
	g.objects.SetTriggered(id, t, x)
}
func (g *triggersPort) Options(id ObjectID, a model.Announcement) Options {
	return g.targeting.optionsFor((*targetingPort)(g), a, (*targetingView)((*Game)(g).viewOf(id)), id)
}
func (g *triggersPort) ChooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	return g.targeting.chooseAnnounced((*targetingPort)(g), id, o, p)
}
func (g *triggersPort) SetChoices(id ObjectID, modes []int, targets [][]Target) {
	g.targeting.setChoices((*targetingPort)(g), id, modes, targets)
}
func (g *triggersPort) RemoveObject(id ObjectID) {
	g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
}

func (g *triggersPort) InGame(p PlayerID) bool   { return g.players.InGame(p) }
func (g *triggersPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
