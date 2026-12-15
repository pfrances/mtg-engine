package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// zoneChangesPort is the game as its zone changes ask it.
type zoneChangesPort Game

func (g *zoneChangesPort) BeginSimultaneous()   { g.batch.begin() }
func (g *zoneChangesPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *zoneChangesPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }
func (g *zoneChangesPort) HostLeft(id ObjectID) { g.batch.hostLeft(id) }

func (g *zoneChangesPort) NoteTriggers(c objects.Card, f *cardtext.Face) objects.Card {
	g.triggers.noteTriggers(&c, f)
	return c
}

func (g *zoneChangesPort) NoteTriggersOn(c CardID, f *cardtext.Face) {
	g.triggers.noteTriggers(g.objects.Card(c), f)
}

func (g *zoneChangesPort) AddCard(c objects.Card) CardID { return g.objects.AddCard(c) }
func (g *zoneChangesPort) Add(o objects.Spec) ObjectID   { return g.objects.Add(o) }
func (g *zoneChangesPort) Remove(id ObjectID)            { g.objects.Remove(id) }
func (g *zoneChangesPort) PutOnBottom(id ObjectID)       { g.objects.PutOnBottom(id) }
func (g *zoneChangesPort) MarkToken(c CardID)            { g.objects.MarkToken(c) }
func (g *zoneChangesPort) MarkCopy(c CardID)             { g.objects.MarkCopy(c) }
func (g *zoneChangesPort) BecomeToken(id ObjectID)       { g.objects.BecomeToken(id) }
func (g *zoneChangesPort) Exists(id ObjectID) bool       { return g.objects.Exists(id) }
func (g *zoneChangesPort) IsToken(id ObjectID) bool      { return g.objects.IsToken(id) }
func (g *zoneChangesPort) IsCopy(id ObjectID) bool       { return g.objects.IsCopy(id) }

func (g *zoneChangesPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *zoneChangesPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *zoneChangesPort) Owner(id ObjectID) PlayerID { return g.objects.Owner(id) }
func (g *zoneChangesPort) CardOf(id ObjectID) CardID  { return g.objects.Object(id).Card() }
func (g *zoneChangesPort) IsAbility(id ObjectID) bool { return g.objects.IsAbility(id) }
func (g *zoneChangesPort) HasLastKnown(id ObjectID) bool {
	return g.objects.Object(id).LastKnown != nil
}
func (g *zoneChangesPort) TurnedOver(id ObjectID) int { return g.objects.Object(id).TurnedOver() }
func (g *zoneChangesPort) LifeSymbols(id ObjectID) int {
	return g.objects.Object(id).Cast().LifeSymbols
}
func (g *zoneChangesPort) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}

func (g *zoneChangesPort) SetController(id ObjectID, p PlayerID) { g.objects.SetController(id, p) }
func (g *zoneChangesPort) SetTapped(id ObjectID, tapped bool)    { g.objects.SetTapped(id, tapped) }
func (g *zoneChangesPort) KeepLastKnown(id ObjectID, c layers.Characteristics) {
	g.objects.KeepLastKnownOf(id, c)
}
func (g *zoneChangesPort) ForgetThoseThatStayed(ids []ObjectID) { g.objects.ForgetThoseThatStayed(ids) }

func (g *zoneChangesPort) Tick() cardtext.Timestamp { return g.layers.Tick() }
func (g *zoneChangesPort) Number() int              { return g.turn.Number() }
func (g *zoneChangesPort) LayersChanged()           { g.settling.layersChanged((*settlingPort)(g)) }
func (g *zoneChangesPort) RemoveFromCombat(id ObjectID) {
	g.combat.RemoveFromCombat(id)
}

func (g *zoneChangesPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *zoneChangesPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *zoneChangesPort) HasKeyword(id ObjectID, k Keyword) bool {
	return (*Game)(g).hasKeyword(id, k)
}
func (g *zoneChangesPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}
func (g *zoneChangesPort) ControllerIn(id ObjectID, z model.Zone, controller PlayerID) PlayerID {
	return g.layers.ControllerIn((*layersPort)(g), id, z, controller)
}
func (g *zoneChangesPort) FaceUp(id ObjectID) *cardtext.Face {
	return g.layers.FaceUp((*layersPort)(g), id)
}
func (g *zoneChangesPort) CopiedFace(as *model.EntersAsCopy) *cardtext.Face {
	return (*Game)(g).copiedFace(as)
}
func (g *zoneChangesPort) Alone(id ObjectID, st layers.ObjectState) bool {
	return g.layers.Alone((*layersPort)(g), id, st)
}
func (g *zoneChangesPort) Table(others []ObjectID) []layers.Row {
	return g.layers.Table((*layersPort)(g), others)
}
func (g *zoneChangesPort) TableIn(id ObjectID, st layers.ObjectState) []layers.Row {
	return g.layers.TableIn((*layersPort)(g), id, st)
}

func (g *zoneChangesPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.together) }
func (g *zoneChangesPort) Report(err error) { g.checks.Report(err) }

func (g *zoneChangesPort) NewMoveProcess(e model.ProposedMove, enters layers.ObjectState) replacement.Process[model.ProposedMove] {
	return replacement.NewMoveProcess((*replacementPort)(g), e, enters)
}

func (g *zoneChangesPort) Replace(r replacement.Process[model.ProposedMove]) model.ProposedMove {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *zoneChangesPort) ReplaceAll(rs []replacement.Process[model.ProposedMove]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *zoneChangesPort) AttachingAsItEnters(m objects.ZoneMove) (attachTo ObjectID, left model.LeftZone, enters bool) {
	left, enters = g.attachment.attachingAsItEnters((*attachmentPort)(g), &m)
	return m.AttachTo, left, enters
}

func (g *zoneChangesPort) Attach(id, to ObjectID) {
	g.attachment.attach((*attachmentPort)(g), id, to)
}

func (g *zoneChangesPort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}
