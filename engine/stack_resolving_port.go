package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// stackResolvingPort is the game as its resolution of the stack asks it.
type stackResolvingPort Game

func (g *stackResolvingPort) Stack() []model.ObjectID          { return g.objects.Stack() }
func (g *stackResolvingPort) IsAbility(id model.ObjectID) bool { return g.objects.IsAbility(id) }
func (g *stackResolvingPort) Ability(id model.ObjectID) objects.OnStack {
	return g.objects.Object(id).Ability()
}
func (g *stackResolvingPort) Triggering(id model.ObjectID) *model.Triggering {
	return g.objects.Object(id).Triggering()
}
func (g *stackResolvingPort) Cast(id model.ObjectID) objects.CastRecord {
	return g.objects.Object(id).Cast()
}
func (g *stackResolvingPort) State(id model.ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *stackResolvingPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }

func (g *stackResolvingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *stackResolvingPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}

func (g *stackResolvingPort) ViewOf(id model.ObjectID) *view { return (*Game)(g).viewOf(id) }
func (g *stackResolvingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

// Resolution returns the resolution of the spell or ability, which its instructions are followed in (608.2c).
func (g *stackResolvingPort) Resolution(id model.ObjectID) *resolution {
	return &resolution{view: *(*Game)(g).viewOf(id), object: id}
}

func (g *stackResolvingPort) IsLegalTarget(instance model.TargetInstance, t model.Target, v *view, spell model.ObjectID) bool {
	return targeting.IsLegalTarget((*targetingPort)(g), instance, t, (*targetingView)(v), spell)
}

func (g *stackResolvingPort) Bestowed(id model.ObjectID) bool {
	return attaching.Bestowed((*attachingPort)(g), id)
}

func (g *stackResolvingPort) RulesEffects() []rules.Effect {
	return rules.EffectsInForce((*rulesPort)(g))
}
func (g *stackResolvingPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}

func (g *stackResolvingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *stackResolvingPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *stackResolvingPort) CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	g.triggers.CreateDelayed((*triggersPort)(g), source, controller, a)
}

func (g *stackResolvingPort) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.effects.Create((*effectsPort)(g), source, you, until, c)
}

func (g *stackResolvingPort) DropUnstartedEffects() { g.effects.DropUnstarted() }

func (g *stackResolvingPort) AfterResolving() { g.turn.AfterResolving((*turnPort)(g)) }
