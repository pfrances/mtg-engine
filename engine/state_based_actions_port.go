package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// stateBasedActionsPort is the game as its state-based actions ask it.
type stateBasedActionsPort Game

func (g *stateBasedActionsPort) Count() model.PlayerID { return g.world.Count() }

func (g *stateBasedActionsPort) HasLeft(p model.PlayerID) bool { return g.world.Players.HasLeft(p) }
func (g *stateBasedActionsPort) Life(p model.PlayerID) int     { return g.world.Players.Life(p) }
func (g *stateBasedActionsPort) DrewFromEmpty(p model.PlayerID) bool {
	return g.world.Players.DrewFromEmpty(p)
}
func (g *stateBasedActionsPort) Counters(p model.PlayerID) model.Counters {
	return g.world.Players.Counters(p)
}

func (g *stateBasedActionsPort) MostCommanderDamage(p model.PlayerID) int {
	return g.world.Players.MostCommanderDamage(p)
}
func (g *stateBasedActionsPort) CantLoseGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantLoseGame]((*rulesPort)(g), p)
}
func (g *stateBasedActionsPort) Format() model.Format { return g.format }
func (g *stateBasedActionsPort) ForgetDrawFromEmpty(p model.PlayerID) {
	g.world.Players.ForgetDrawFromEmpty(p)
}
func (g *stateBasedActionsPort) LookBack(players []model.PlayerID) {
	leaving.LookBack((*leavingPort)(g), players)
}

func (g *stateBasedActionsPort) Depart(players []model.PlayerID) {
	leaving.Depart((*leavingPort)(g), players)
}

func (g *stateBasedActionsPort) Active() model.PlayerID { return g.world.Turn.Active() }
func (g *stateBasedActionsPort) InAPNAPOrder(active model.PlayerID) []model.PlayerID {
	return g.world.Players.InAPNAPOrder(active)
}

func (g *stateBasedActionsPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *stateBasedActionsPort) Stack() []model.ObjectID       { return g.world.Objects.Stack() }
func (g *stateBasedActionsPort) Exiled() []model.ObjectID      { return g.world.Objects.Exiled() }
func (g *stateBasedActionsPort) Library(p model.PlayerID) []model.ObjectID {
	return g.world.Objects.Library(p)
}
func (g *stateBasedActionsPort) Hand(p model.PlayerID) []model.ObjectID {
	return g.world.Objects.Hand(p)
}
func (g *stateBasedActionsPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.world.Graveyard(p)
}

func (g *stateBasedActionsPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.world.Objects.CommandZone(p)
}

func (g *stateBasedActionsPort) Zone(id model.ObjectID) model.Zone      { return g.world.Zone(id) }
func (g *stateBasedActionsPort) Owner(id model.ObjectID) model.PlayerID { return g.world.Owner(id) }
func (g *stateBasedActionsPort) IsAbility(id model.ObjectID) bool {
	return g.world.Objects.IsAbility(id)
}
func (g *stateBasedActionsPort) IsToken(id model.ObjectID) bool { return g.world.Objects.IsToken(id) }
func (g *stateBasedActionsPort) IsCopy(id model.ObjectID) bool  { return g.world.Objects.IsCopy(id) }
func (g *stateBasedActionsPort) IsCommander(id model.ObjectID) bool {
	return g.world.Objects.IsCommander(id)
}
func (g *stateBasedActionsPort) StayedOutOfCommandZone(id model.ObjectID) bool {
	return g.world.Objects.Object(id).StayedOutOfCommandZone()
}

func (g *stateBasedActionsPort) SetStayedOutOfCommandZone(id model.ObjectID) {
	g.world.Objects.SetStayedOutOfCommandZone(id, true)
}

func (g *stateBasedActionsPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *stateBasedActionsPort) Controller(id model.ObjectID) model.PlayerID {
	return g.world.Controller(id)
}

func (g *stateBasedActionsPort) CountersOn(id model.ObjectID) model.Counters {
	return g.world.Objects.Object(id).Counters
}
func (g *stateBasedActionsPort) ChapterAbilityPending(id model.ObjectID) bool {
	return g.triggers.ChapterPending((*triggersPort)(g), id)
}
func (g *stateBasedActionsPort) Damage(id model.ObjectID) int {
	return g.world.Objects.Object(id).Damage()
}
func (g *stateBasedActionsPort) Deathtouched(id model.ObjectID) bool {
	return g.world.Objects.Object(id).Deathtouched()
}
func (g *stateBasedActionsPort) ClearDeathtouched(id model.ObjectID) {
	g.world.Objects.ClearDeathtouched(id)
}

func (g *stateBasedActionsPort) CanBeDestroyed(id model.ObjectID) bool {
	return permanents.CanBeDestroyed(&g.world, id)
}

func (g *stateBasedActionsPort) Destroying(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return permanents.Destroying(&g.world, ms, ids...)
}

func (g *stateBasedActionsPort) Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return permanents.Sacrificing(ms, ids...)
}

func (g *stateBasedActionsPort) IllegalAttachments() (graveyard, unattached []model.ObjectID) {
	return attaching.IllegalAttachments((*attachingPort)(g))
}

func (g *stateBasedActionsPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}

func (g *stateBasedActionsPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.world.Objects.Object(id).AttachedTo
}

func (g *stateBasedActionsPort) Unattach(id model.ObjectID) {
	attaching.Unattach((*attachingPort)(g), id)
}

func (g *stateBasedActionsPort) Choose(c choices.Choice) []choices.Option {
	return (*Game)(g).choose(c)
}
func (g *stateBasedActionsPort) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }

func (g *stateBasedActionsPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *stateBasedActionsPort) EndSimultaneous()   { g.world.End((*asks)(g)) }

func (g *stateBasedActionsPort) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove((*countersPort)(g), id, kind, n)
}

func (g *stateBasedActionsPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject(&g.world, (*asks)(g), id)
}

func (g *stateBasedActionsPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll(&g.world, (*asks)(g), ms)
}
func (g *stateBasedActionsPort) PutTriggersOnStack(order []model.PlayerID) bool {
	return g.triggers.PutTriggersOnStack((*triggersPort)(g), order)
}

func (g *stateBasedActionsPort) EndIfDecided() bool { return g.outcome.Decide(g.world.Players) }
