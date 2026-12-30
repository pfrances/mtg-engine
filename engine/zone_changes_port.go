package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// zoneChangesPort is the game as its zone changes ask it.
type zoneChangesPort Game

func (g *zoneChangesPort) BeginSimultaneous()   { g.batch.Begin() }
func (g *zoneChangesPort) EndSimultaneous()     { g.batch.End((*batchPort)(g)) }
func (g *zoneChangesPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }

func (g *zoneChangesPort) NewCard(def *cardtext.Entry, owner model.PlayerID, commander bool) model.CardID {
	return g.objects.NewCard(def, owner, commander)
}
func (g *zoneChangesPort) Add(o objects.Spec) model.ObjectID           { return g.objects.Add(o) }
func (g *zoneChangesPort) Remove(id model.ObjectID)                    { g.objects.Remove(id) }
func (g *zoneChangesPort) LibraryOf(p model.PlayerID) []model.ObjectID { return g.objects.Library(p) }
func (g *zoneChangesPort) PutInLibrary(id model.ObjectID, cardsAbove int) {
	g.objects.PutInLibrary(id, cardsAbove)
}
func (g *zoneChangesPort) Arranged(owner model.PlayerID, cards []model.ObjectID) {
	g.knowledge.Arranged(owner, cards)
}
func (g *zoneChangesPort) MarkToken(c model.CardID)        { g.objects.MarkToken(c) }
func (g *zoneChangesPort) MarkEmblem(c model.CardID)       { g.objects.MarkEmblem(c) }
func (g *zoneChangesPort) MarkCopy(c model.CardID)         { g.objects.MarkCopy(c) }
func (g *zoneChangesPort) BecomeToken(id model.ObjectID)   { g.objects.BecomeToken(id) }
func (g *zoneChangesPort) Exists(id model.ObjectID) bool   { return g.objects.Exists(id) }
func (g *zoneChangesPort) IsToken(id model.ObjectID) bool  { return g.objects.IsToken(id) }
func (g *zoneChangesPort) IsEmblem(id model.ObjectID) bool { return g.objects.IsEmblem(id) }
func (g *zoneChangesPort) IsCopy(id model.ObjectID) bool   { return g.objects.IsCopy(id) }
func (g *zoneChangesPort) Exiled() []model.ObjectID        { return g.objects.Exiled() }
func (g *zoneChangesPort) OpponentBecameMonarchSince(p model.PlayerID, at cardtext.Timestamp) bool {
	return g.monarch.OpponentBecameSince(p, at)
}
func (g *zoneChangesPort) Until(id model.ObjectID) objects.Until {
	return g.objects.Object(id).Until()
}

func (g *zoneChangesPort) ShownOnTop(id model.ObjectID) { rememberShown((*Game)(g), id) }
func (g *zoneChangesPort) KnownMoved(was, now model.ObjectID) {
	g.knowledge.Moved((*knowingPort)(g), was, now)
}
func (g *zoneChangesPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *zoneChangesPort) State(id model.ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *zoneChangesPort) Owner(id model.ObjectID) model.PlayerID { return g.objects.Owner(id) }
func (g *zoneChangesPort) CardOf(id model.ObjectID) model.CardID  { return g.objects.Object(id).Card() }
func (g *zoneChangesPort) Stack() []model.ObjectID                { return g.objects.Stack() }
func (g *zoneChangesPort) IsAbility(id model.ObjectID) bool       { return g.objects.IsAbility(id) }
func (g *zoneChangesPort) HasLastKnown(id model.ObjectID) bool {
	return g.objects.Object(id).LastKnown != nil
}
func (g *zoneChangesPort) TurnedOver(id model.ObjectID) int { return g.objects.Object(id).TurnedOver() }
func (g *zoneChangesPort) Entry(id model.ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}

func (g *zoneChangesPort) KeepLastKnown(id model.ObjectID, c layers.Characteristics, controller model.PlayerID) {
	g.objects.KeepLastKnownOf(id, c, controller)
}
func (g *zoneChangesPort) ForgetThoseThatStayed(ids []model.ObjectID) {
	g.objects.ForgetThoseThatStayed(ids)
}

func (g *zoneChangesPort) Tick() cardtext.Timestamp           { return g.layers.Tick() }
func (g *zoneChangesPort) Number() int                        { return g.turn.Number() }
func (g *zoneChangesPort) LayersChanged()                     { g.layers.Changed() }
func (g *zoneChangesPort) IsCommander(id model.ObjectID) bool { return g.objects.IsCommander(id) }
func (g *zoneChangesPort) HandChanged()                       { g.layers.ChangedIfRead(layers.Hands) }
func (g *zoneChangesPort) CommanderMoved()                    { g.layers.ChangedIfRead(layers.Commanders) }
func (g *zoneChangesPort) RemoveLeaverFromCombat(id model.ObjectID) {
	g.combat.RemoveAsItLeaves((*combatPort)(g), id)
}

func (g *zoneChangesPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *zoneChangesPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *zoneChangesPort) PhasedOutController(id model.ObjectID) model.PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}
func (g *zoneChangesPort) ControllerIn(id model.ObjectID, z model.Zone, controller model.PlayerID) model.PlayerID {
	return g.layers.ControllerIn((*layersPort)(g), id, z, controller)
}
func (g *zoneChangesPort) Alone(id model.ObjectID, st layers.ObjectState) bool {
	return g.layers.Alone((*layersPort)(g), id, st)
}
func (g *zoneChangesPort) Table(others []model.ObjectID) []layers.Row {
	return g.layers.Table((*layersPort)(g), others)
}
func (g *zoneChangesPort) TableIn(id model.ObjectID, st layers.ObjectState) []layers.Row {
	return g.layers.TableIn((*layersPort)(g), id, st)
}

func (g *zoneChangesPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.together) }
func (g *zoneChangesPort) Report(err error) { g.checks.Report(err) }

func (g *zoneChangesPort) NewZoneChangeProcess(e model.ProposedZoneChange, enters layers.ObjectState) replacement.Process[model.ProposedZoneChange] {
	return replacement.NewZoneChangeProcess((*replacementPort)(g), e, enters)
}

func (g *zoneChangesPort) Replace(r replacement.Process[model.ProposedZoneChange]) model.ProposedZoneChange {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *zoneChangesPort) ReplaceAll(rs []replacement.Process[model.ProposedZoneChange]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *zoneChangesPort) AttachingAsItEnters(m objects.ZoneChange) (attachTo model.ObjectID, left model.LeftZone, enters bool) {
	left, enters = attaching.AsItEnters((*attachingPort)(g), &m)
	return m.AttachTo, left, enters
}

func (g *zoneChangesPort) EnterAttached(id, to model.ObjectID) {
	attaching.EnterAttached((*attachingPort)(g), id, to)
}

func (g *zoneChangesPort) CountersItEntersWith(id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters {
	return counters.EnteringWith((*countersPort)(g), id, st, lifeSymbols, c)
}

func (g *zoneChangesPort) NoteCopy(id model.ObjectID, values *cardtext.Face) {
	g.objects.NoteCopy(id, values)
}

func (g *zoneChangesPort) CopyUntil(id model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face) {
	g.effects.Copy((*effectsPort)(g), id, you, until, values, id)
}

func (g *zoneChangesPort) PutEntersWith(putter model.PlayerID, id model.ObjectID, c model.Counters) {
	counters.PutEntering((*countersPort)(g), putter, id, c)
}

func (g *zoneChangesPort) ReturnAfter(id model.ObjectID, u objects.Until) {
	g.objects.ReturnAfter(id, u)
}
