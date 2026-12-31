package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// triggersPort is the game as its triggered abilities ask it.
type triggersPort Game

func (g *triggersPort) ChecksCards() bool             { return g.checks.Cards }
func (g *triggersPort) Name(id model.ObjectID) string { return (*Game)(g).name(id) }
func (g *triggersPort) Report(err error)              { g.checks.Report(err) }

func (g *triggersPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *triggersPort) Latest() cardtext.Timestamp { return g.world.Layers.Latest() }

func (g *triggersPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *triggersPort) CardTriggers(id model.ObjectID) (model.ZoneSet, model.EventKinds) {
	return g.world.Objects.CardTriggers(id)
}
func (g *triggersPort) LastKnown(id model.ObjectID) *layers.Characteristics {
	return g.world.Objects.Object(id).LastKnown
}

func (g *triggersPort) Table() []layers.Row { return g.world.Layers.Table((*layersPort)(g), nil) }
func (g *triggersPort) IDs() model.ObjectID { return g.world.Objects.IDs() }
func (g *triggersPort) TriggerKinds(z model.Zone) model.EventKinds {
	return g.world.Objects.TriggerKinds(z)
}
func (g *triggersPort) GrantedTriggers() model.EventKinds {
	return g.world.Layers.Summary((*layersPort)(g)).GrantedTriggers
}
func (g *triggersPort) ReplicatePaid(id model.ObjectID) cardtext.AbilityKey {
	return g.world.Objects.Object(id).Cast().Replicate
}
func (g *triggersPort) TriggeredThisTurn(id model.ObjectID, k cardtext.AbilityKey) bool {
	return g.world.Objects.UsedIn(id, k, g.world.Turn.Number())
}
func (g *triggersPort) MarkTriggered(id model.ObjectID, k cardtext.AbilityKey) {
	g.world.Objects.MarkUsed(id, k, g.world.Turn.Number())
}
func (g *triggersPort) DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool {
	return g.world.Objects.DoneIn(a, p, g.world.Turn.Number())
}
func (g *triggersPort) SetSourceAbility(id model.ObjectID, a objects.SourceAbility) {
	g.world.Objects.SetSourceAbility(id, a)
}
func (g *triggersPort) UnmarkTriggered(id model.ObjectID, k cardtext.AbilityKey) {
	g.world.Objects.UnmarkUsed(id, k, g.world.Turn.Number())
}
func (g *triggersPort) MonarchAbilities() (model.PlayerID, []model.TriggeredAbility) {
	return g.monarch.Abilities()
}
func (g *triggersPort) Count() model.PlayerID { return g.world.Count() }
func (g *triggersPort) Listed(z model.Zone, owner model.PlayerID) []model.ObjectID {
	return g.world.Objects.Listed(z, owner)
}
func (g *triggersPort) Recomputes() bool { return g.world.Checks.Sampled(&g.world.Checks.Sources) }

func (g *triggersPort) Abilities(id model.ObjectID) []cardtext.Ability {
	return (*Game)(g).characteristics(id).Abilities
}
func (g *triggersPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }

func (g *triggersPort) AdditionalTriggerRules() []rules.Rule[model.AdditionalTrigger] {
	return rules.InForce[model.AdditionalTrigger]((*rulesPort)(g))
}

func (g *triggersPort) Stack() []model.ObjectID { return g.world.Objects.Stack() }
func (g *triggersPort) Source(id model.ObjectID) model.ObjectID {
	return g.world.Objects.Object(id).Source
}
func (g *triggersPort) Ability(id model.ObjectID) objects.OnStack {
	return g.world.Objects.Object(id).Ability()
}

func (g *triggersPort) XOf(id model.ObjectID) int { return g.world.Objects.Object(id).Cast().X }
func (g *triggersPort) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility(&g.world, source, ability, controller)
}
func (g *triggersPort) SetTriggered(id model.ObjectID, t *model.Triggering, at cardtext.Timestamp, x int) {
	g.world.Objects.SetTriggered(id, t, at, x)
}
func (g *triggersPort) SetSourceTurnedOver(id model.ObjectID, n int) {
	g.world.Objects.SetSourceTurnedOver(id, n)
}
func (g *triggersPort) TurnedOver(id model.ObjectID) int {
	return g.world.Objects.Object(id).TurnedOver()
}
func (g *triggersPort) AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	return targeting.AnnounceAsPut((*targetingPort)(g), id, a, p)
}

func (g *triggersPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject(&g.world, (*asks)(g), id)
}

func (g *triggersPort) InGame(p model.PlayerID) bool             { return g.world.InGame(p) }
func (g *triggersPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
