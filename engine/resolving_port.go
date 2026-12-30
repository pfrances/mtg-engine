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

func (g *resolvingPort) Stack() []model.ObjectID          { return g.objects.Stack() }
func (g *resolvingPort) Exists(id model.ObjectID) bool    { return g.objects.Exists(id) }
func (g *resolvingPort) IsAbility(id model.ObjectID) bool { return g.objects.IsAbility(id) }
func (g *resolvingPort) Ability(id model.ObjectID) objects.OnStack {
	return g.objects.Object(id).Ability()
}
func (g *resolvingPort) Triggering(id model.ObjectID) *model.Triggering {
	return g.objects.Object(id).Triggering()
}
func (g *resolvingPort) Cast(id model.ObjectID) objects.CastRecord {
	return g.objects.Object(id).Cast()
}
func (g *resolvingPort) State(id model.ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *resolvingPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }

func (g *resolvingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *resolvingPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}

func (g *resolvingPort) SourceAbility(id model.ObjectID) objects.SourceAbility {
	return g.objects.SourceAbility(id)
}
func (g *resolvingPort) DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool {
	return g.objects.DoneIn(a, p, g.turn.Number())
}
func (g *resolvingPort) MarkDone(a objects.SourceAbility, p model.PlayerID) {
	g.objects.MarkDone(a, p, g.turn.Number())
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
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *resolvingPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *resolvingPort) CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	g.triggers.CreateDelayed((*triggersPort)(g), source, controller, a)
}

func (g *resolvingPort) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.effects.Create((*effectsPort)(g), source, you, until, c)
}

func (g *resolvingPort) DropUnstartedEffects() { g.effects.DropUnstarted() }

func (g *resolvingPort) AfterResolving() { g.turn.AfterResolving((*turnPort)(g)) }
