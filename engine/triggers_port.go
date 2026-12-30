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

func (g *triggersPort) Latest() cardtext.Timestamp { return g.layers.Latest() }

func (g *triggersPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *triggersPort) CardTriggers(id model.ObjectID) (model.ZoneSet, model.EventKinds) {
	return g.objects.CardTriggers(id)
}
func (g *triggersPort) LastKnown(id model.ObjectID) *layers.Characteristics {
	return g.objects.Object(id).LastKnown
}

func (g *triggersPort) Table() []layers.Row { return g.layers.Table((*layersPort)(g), nil) }
func (g *triggersPort) IDs() model.ObjectID { return g.objects.IDs() }
func (g *triggersPort) TriggerKinds(z model.Zone) model.EventKinds {
	return g.objects.TriggerKinds(z)
}
func (g *triggersPort) GrantedTriggers() model.EventKinds {
	return g.layers.Summary((*layersPort)(g)).GrantedTriggers
}
func (g *triggersPort) ReplicatePaid(id model.ObjectID) cardtext.AbilityKey {
	return g.objects.Object(id).Cast().Replicate
}
func (g *triggersPort) TriggeredThisTurn(id model.ObjectID, k cardtext.AbilityKey) bool {
	return g.objects.UsedIn(id, k, g.turn.Number())
}
func (g *triggersPort) MarkTriggered(id model.ObjectID, k cardtext.AbilityKey) {
	g.objects.MarkUsed(id, k, g.turn.Number())
}
func (g *triggersPort) DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool {
	return g.objects.DoneIn(a, p, g.turn.Number())
}
func (g *triggersPort) SetSourceAbility(id model.ObjectID, a objects.SourceAbility) {
	g.objects.SetSourceAbility(id, a)
}
func (g *triggersPort) UnmarkTriggered(id model.ObjectID, k cardtext.AbilityKey) {
	g.objects.UnmarkUsed(id, k, g.turn.Number())
}
func (g *triggersPort) MonarchAbilities() (model.PlayerID, []model.TriggeredAbility) {
	return g.monarch.Abilities()
}
func (g *triggersPort) Count() model.PlayerID { return g.players.Count() }
func (g *triggersPort) Listed(z model.Zone, owner model.PlayerID) []model.ObjectID {
	return g.objects.Listed(z, owner)
}
func (g *triggersPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.sources) }

func (g *triggersPort) Abilities(id model.ObjectID) []cardtext.Ability {
	return (*Game)(g).characteristics(id).Abilities
}
func (g *triggersPort) Controller(id model.ObjectID) model.PlayerID { return (*Game)(g).controller(id) }

func (g *triggersPort) AdditionalTriggerRules() []rules.Rule[model.AdditionalTrigger] {
	return rules.InForce[model.AdditionalTrigger]((*rulesPort)(g))
}

func (g *triggersPort) Stack() []model.ObjectID { return g.objects.Stack() }
func (g *triggersPort) Source(id model.ObjectID) model.ObjectID {
	return g.objects.Object(id).Source
}
func (g *triggersPort) Ability(id model.ObjectID) objects.OnStack {
	return g.objects.Object(id).Ability()
}

func (g *triggersPort) XOf(id model.ObjectID) int { return g.objects.Object(id).Cast().X }
func (g *triggersPort) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility((*zoneChangesPort)(g), source, ability, controller)
}
func (g *triggersPort) SetTriggered(id model.ObjectID, t *model.Triggering, at cardtext.Timestamp, x int) {
	g.objects.SetTriggered(id, t, at, x)
}
func (g *triggersPort) SetSourceTurnedOver(id model.ObjectID, n int) {
	g.objects.SetSourceTurnedOver(id, n)
}
func (g *triggersPort) TurnedOver(id model.ObjectID) int { return g.objects.Object(id).TurnedOver() }
func (g *triggersPort) AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	return targeting.AnnounceAsPut((*targetingPort)(g), id, a, p)
}

func (g *triggersPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *triggersPort) InGame(p model.PlayerID) bool             { return g.players.InGame(p) }
func (g *triggersPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
