package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// stateBasedActionsPort is the game as its state-based actions, and the players leaving, ask it.
type stateBasedActionsPort Game

func (g *stateBasedActionsPort) Count() PlayerID        { return g.players.Count() }
func (g *stateBasedActionsPort) InGame(p PlayerID) bool { return g.players.InGame(p) }
func (g *stateBasedActionsPort) InGameCount() int       { return g.players.InGameCount() }

func (g *stateBasedActionsPort) HasLeft(p PlayerID) bool       { return g.players.HasLeft(p) }
func (g *stateBasedActionsPort) Life(p PlayerID) int           { return g.players.Life(p) }
func (g *stateBasedActionsPort) DrewFromEmpty(p PlayerID) bool { return g.players.DrewFromEmpty(p) }
func (g *stateBasedActionsPort) Counters(p PlayerID) model.Counters {
	return g.players.Counters(p)
}

func (g *stateBasedActionsPort) MostCommanderDamage(p PlayerID) int {
	return g.players.MostCommanderDamage(p)
}
func (g *stateBasedActionsPort) Format() Format { return g.format }
func (g *stateBasedActionsPort) ForgetDrawFromEmpty(p PlayerID) {
	g.players.ForgetDrawFromEmpty(p)
}
func (g *stateBasedActionsPort) Leave(p PlayerID) { g.players.Leave(p) }
func (g *stateBasedActionsPort) LeaveGame(players []PlayerID) {
	g.leaving.leave((*leavingPort)(g), players)
}

func (g *stateBasedActionsPort) Active() PlayerID { return g.turn.Active() }
func (g *stateBasedActionsPort) InAPNAPOrder(active PlayerID) []PlayerID {
	return g.players.InAPNAPOrder(active)
}

func (g *stateBasedActionsPort) Battlefield() []ObjectID       { return g.objects.Battlefield() }
func (g *stateBasedActionsPort) PhasedOut() []ObjectID         { return g.objects.PhasedOut() }
func (g *stateBasedActionsPort) Stack() []ObjectID             { return g.objects.Stack() }
func (g *stateBasedActionsPort) Exiled() []ObjectID            { return g.objects.Exiled() }
func (g *stateBasedActionsPort) Library(p PlayerID) []ObjectID { return g.objects.Library(p) }
func (g *stateBasedActionsPort) Hand(p PlayerID) []ObjectID    { return g.objects.Hand(p) }
func (g *stateBasedActionsPort) Graveyard(p PlayerID) []ObjectID {
	return g.objects.Graveyard(p)
}

func (g *stateBasedActionsPort) CommandZone(p PlayerID) []ObjectID {
	return g.objects.CommandZone(p)
}

func (g *stateBasedActionsPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *stateBasedActionsPort) Owner(id ObjectID) PlayerID   { return g.objects.Owner(id) }
func (g *stateBasedActionsPort) IsAbility(id ObjectID) bool   { return g.objects.IsAbility(id) }
func (g *stateBasedActionsPort) IsToken(id ObjectID) bool     { return g.objects.IsToken(id) }
func (g *stateBasedActionsPort) IsCopy(id ObjectID) bool      { return g.objects.IsCopy(id) }
func (g *stateBasedActionsPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *stateBasedActionsPort) StayedOutOfCommandZone(id ObjectID) bool {
	return g.objects.Object(id).StayedOutOfCommandZone()
}

func (g *stateBasedActionsPort) SetStayedOutOfCommandZone(id ObjectID) {
	g.objects.SetStayedOutOfCommandZone(id, true)
}

func (g *stateBasedActionsPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *stateBasedActionsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *stateBasedActionsPort) ControlledBy(p PlayerID) []ObjectID {
	return g.permanents.controlledBy((*permanentsPort)(g), p)
}

func (g *stateBasedActionsPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}

func (g *stateBasedActionsPort) CountersOn(id ObjectID) model.Counters {
	return g.objects.Object(id).Counters
}
func (g *stateBasedActionsPort) Damage(id ObjectID) int { return g.objects.Object(id).Damage() }
func (g *stateBasedActionsPort) Deathtouched(id ObjectID) bool {
	return g.objects.Object(id).Deathtouched()
}
func (g *stateBasedActionsPort) ClearDeathtouched(id ObjectID) { g.objects.ClearDeathtouched(id) }

func (g *stateBasedActionsPort) CanBeDestroyed(id ObjectID) bool {
	return g.permanents.canBeDestroyed((*permanentsPort)(g), id)
}

func (g *stateBasedActionsPort) Destroying(ms []objects.ZoneMove, ids ...ObjectID) []objects.ZoneMove {
	return g.permanents.destroying((*permanentsPort)(g), ms, ids...)
}

func (g *stateBasedActionsPort) IllegalAttachments() (graveyard, unattached []ObjectID) {
	return attaching.IllegalAttachments((*attachingPort)(g))
}

func (g *stateBasedActionsPort) Unattach(id ObjectID) {
	attaching.Unattach((*attachingPort)(g), id)
}

func (g *stateBasedActionsPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *stateBasedActionsPort) Chosen(c Choice) []int    { return (*Game)(g).chosen(c) }

func (g *stateBasedActionsPort) BeginSimultaneous() { g.batch.begin() }
func (g *stateBasedActionsPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *stateBasedActionsPort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *stateBasedActionsPort) RemoveObject(id ObjectID) {
	g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
}
func (g *stateBasedActionsPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

func (g *stateBasedActionsPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}
func (g *stateBasedActionsPort) KnowTogether(ids []ObjectID) {
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), ids)
}

func (g *stateBasedActionsPort) EndEffectsOfLeaving(p PlayerID) {
	g.effects.endAt((*effectsPort)(g), leftGame(p))
}
func (g *stateBasedActionsPort) LayersChanged() { g.layers.Changed() }

func (g *stateBasedActionsPort) PutTriggersOnStack(order []PlayerID) bool {
	return g.triggers.putTriggersOnStack((*triggersPort)(g), order)
}
