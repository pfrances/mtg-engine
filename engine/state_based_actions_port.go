package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// stateBasedActionsPort is the game as its state-based actions ask it.
type stateBasedActionsPort Game

func (g *stateBasedActionsPort) Count() model.PlayerID { return g.players.Count() }

func (g *stateBasedActionsPort) HasLeft(p model.PlayerID) bool { return g.players.HasLeft(p) }
func (g *stateBasedActionsPort) Life(p model.PlayerID) int     { return g.players.Life(p) }
func (g *stateBasedActionsPort) DrewFromEmpty(p model.PlayerID) bool {
	return g.players.DrewFromEmpty(p)
}
func (g *stateBasedActionsPort) Counters(p model.PlayerID) model.Counters {
	return g.players.Counters(p)
}

func (g *stateBasedActionsPort) MostCommanderDamage(p model.PlayerID) int {
	return g.players.MostCommanderDamage(p)
}
func (g *stateBasedActionsPort) CantLoseGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantLoseGame]((*rulesPort)(g), p)
}
func (g *stateBasedActionsPort) Format() model.Format { return g.format }
func (g *stateBasedActionsPort) ForgetDrawFromEmpty(p model.PlayerID) {
	g.players.ForgetDrawFromEmpty(p)
}
func (g *stateBasedActionsPort) LookBack(players []model.PlayerID) {
	leaving.LookBack((*leavingPort)(g), players)
}

func (g *stateBasedActionsPort) Depart(players []model.PlayerID) {
	leaving.Depart((*leavingPort)(g), players)
}

func (g *stateBasedActionsPort) Active() model.PlayerID { return g.turn.Active() }
func (g *stateBasedActionsPort) InAPNAPOrder(active model.PlayerID) []model.PlayerID {
	return g.players.InAPNAPOrder(active)
}

func (g *stateBasedActionsPort) Battlefield() []model.ObjectID { return g.objects.Battlefield() }
func (g *stateBasedActionsPort) Stack() []model.ObjectID       { return g.objects.Stack() }
func (g *stateBasedActionsPort) Exiled() []model.ObjectID      { return g.objects.Exiled() }
func (g *stateBasedActionsPort) Library(p model.PlayerID) []model.ObjectID {
	return g.objects.Library(p)
}
func (g *stateBasedActionsPort) Hand(p model.PlayerID) []model.ObjectID { return g.objects.Hand(p) }
func (g *stateBasedActionsPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.objects.Graveyard(p)
}

func (g *stateBasedActionsPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.objects.CommandZone(p)
}

func (g *stateBasedActionsPort) Zone(id model.ObjectID) model.Zone      { return g.objects.Object(id).Zone }
func (g *stateBasedActionsPort) Owner(id model.ObjectID) model.PlayerID { return g.objects.Owner(id) }
func (g *stateBasedActionsPort) IsAbility(id model.ObjectID) bool       { return g.objects.IsAbility(id) }
func (g *stateBasedActionsPort) IsToken(id model.ObjectID) bool         { return g.objects.IsToken(id) }
func (g *stateBasedActionsPort) IsCopy(id model.ObjectID) bool          { return g.objects.IsCopy(id) }
func (g *stateBasedActionsPort) IsCommander(id model.ObjectID) bool     { return g.objects.IsCommander(id) }
func (g *stateBasedActionsPort) StayedOutOfCommandZone(id model.ObjectID) bool {
	return g.objects.Object(id).StayedOutOfCommandZone()
}

func (g *stateBasedActionsPort) SetStayedOutOfCommandZone(id model.ObjectID) {
	g.objects.SetStayedOutOfCommandZone(id, true)
}

func (g *stateBasedActionsPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *stateBasedActionsPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}

func (g *stateBasedActionsPort) CountersOn(id model.ObjectID) model.Counters {
	return g.objects.Object(id).Counters
}
func (g *stateBasedActionsPort) ChapterAbilityPending(id model.ObjectID) bool {
	return g.triggers.ChapterPending((*triggersPort)(g), id)
}
func (g *stateBasedActionsPort) Damage(id model.ObjectID) int { return g.objects.Object(id).Damage() }
func (g *stateBasedActionsPort) Deathtouched(id model.ObjectID) bool {
	return g.objects.Object(id).Deathtouched()
}
func (g *stateBasedActionsPort) ClearDeathtouched(id model.ObjectID) { g.objects.ClearDeathtouched(id) }

func (g *stateBasedActionsPort) CanBeDestroyed(id model.ObjectID) bool {
	return g.permanents.CanBeDestroyed((*permanentsPort)(g), id)
}

func (g *stateBasedActionsPort) Destroying(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return g.permanents.Destroying((*permanentsPort)(g), ms, ids...)
}

func (g *stateBasedActionsPort) Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return g.permanents.Sacrificing(ms, ids...)
}

func (g *stateBasedActionsPort) IllegalAttachments() (graveyard, unattached []model.ObjectID) {
	return attaching.IllegalAttachments((*attachingPort)(g))
}

func (g *stateBasedActionsPort) IsPermanent(id model.ObjectID) bool {
	return g.objects.Permanent(id) != nil
}

func (g *stateBasedActionsPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.objects.Object(id).AttachedTo
}

func (g *stateBasedActionsPort) Unattach(id model.ObjectID) {
	attaching.Unattach((*attachingPort)(g), id)
}

func (g *stateBasedActionsPort) Choose(c choices.Choice) []choices.Option {
	return (*Game)(g).choose(c)
}
func (g *stateBasedActionsPort) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }

func (g *stateBasedActionsPort) BeginSimultaneous() { g.batch.Begin() }
func (g *stateBasedActionsPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *stateBasedActionsPort) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove((*countersPort)(g), id, kind, n)
}

func (g *stateBasedActionsPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *stateBasedActionsPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}
func (g *stateBasedActionsPort) PutTriggersOnStack(order []model.PlayerID) bool {
	return g.triggers.PutTriggersOnStack((*triggersPort)(g), order)
}

func (g *stateBasedActionsPort) EndIfDecided() bool { return g.outcome.Decide(g.players) }
