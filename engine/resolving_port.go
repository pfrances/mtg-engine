package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// resolvingPort is the game as its resolution of the stack asks it.
type resolvingPort Game

func (g *resolvingPort) Stack() []model.ObjectID          { return g.world.Objects.Stack() }
func (g *resolvingPort) Exists(id model.ObjectID) bool    { return g.world.Objects.Exists(id) }
func (g *resolvingPort) IsAbility(id model.ObjectID) bool { return g.world.Objects.IsAbility(id) }
func (g *resolvingPort) Ability(id model.ObjectID) objects.OnStack {
	return g.world.Objects.Object(id).Ability()
}
func (g *resolvingPort) Triggering(id model.ObjectID) *model.Triggering {
	return g.world.Objects.Object(id).Triggering()
}
func (g *resolvingPort) Cast(id model.ObjectID) objects.CastRecord {
	return g.world.Objects.Object(id).Cast()
}
func (g *resolvingPort) State(id model.ObjectID) layers.ObjectState {
	return g.world.Objects.Object(id).ObjectState
}
func (g *resolvingPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }

func (g *resolvingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *resolvingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }

func (g *resolvingPort) SourceAbility(id model.ObjectID) objects.SourceAbility {
	return g.world.Objects.SourceAbility(id)
}
func (g *resolvingPort) DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool {
	return g.world.Objects.DoneIn(a, p, g.world.Turn.Number())
}
func (g *resolvingPort) MarkDone(a objects.SourceAbility, p model.PlayerID) {
	g.world.Objects.MarkDone(a, p, g.world.Turn.Number())
}

func (g *resolvingPort) SightOf(id model.ObjectID) resolving.Sight {
	return (*targetingView)((*Game)(g).viewOf(id))
}
func (g *resolvingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

// Resolution returns the resolution of the spell or ability, which its instructions are followed in (608.2c).
func (g *resolvingPort) Resolution(id model.ObjectID) resolving.Resolution {
	return &resolution{view: *(*Game)(g).viewOf(id), object: id}
}

func (g *resolvingPort) IsLegalTarget(instance model.TargetInstance, t model.Target, v resolving.Sight, spell model.ObjectID) bool {
	return targeting.IsLegalTarget((*targetingPort)(g), instance, t, v, spell)
}

func (g *resolvingPort) TargetingIn(c layers.Characteristics) objects.OnStack { return targetingIn(c) }

func (g *resolvingPort) WarpExile(permanent model.ObjectID) model.TriggeredAbility {
	return warpExile(permanent)
}

func (g *resolvingPort) Bestowed(id model.ObjectID) bool {
	return attaching.Bestowed((*attachingPort)(g), id)
}

func (g *resolvingPort) RulesEffects() []rules.Effect {
	return rules.EffectsInForce((*rulesPort)(g))
}
func (g *resolvingPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}

func (g *resolvingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move(&g.world, (*asks)(g), m)
}

func (g *resolvingPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject(&g.world, (*asks)(g), id)
}

func (g *resolvingPort) CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	g.triggers.CreateDelayed((*triggersPort)(g), source, controller, a)
}

func (g *resolvingPort) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.world.Effects.Create((*effectsPort)(g), source, you, until, c)
}

func (g *resolvingPort) DropUnstartedEffects() { g.world.Effects.DropUnstarted() }

func (g *resolvingPort) AfterResolving() { g.world.Turn.AfterResolving((*turnPort)(g)) }
