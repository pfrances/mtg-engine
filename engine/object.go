package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id ObjectID) string {
	if !g.objects.Known(id) {
		return ""
	}
	return g.characteristics(id).Name
}

// Power returns the object's power (208.1), counters included (122.1a); an object that has ceased to exist keeps the power it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Power(id ObjectID) int {
	if !g.objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Power
}

// Toughness returns the object's toughness (208.1), counters included (122.1a); an object that has ceased to exist keeps the toughness it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Toughness(id ObjectID) int {
	if !g.objects.Known(id) {
		return 0
	}
	return g.characteristics(id).Toughness
}

// Controller returns the player who controls the object (108.4); an object that has ceased to exist keeps the controller it last had.
// ok is false for an ID no object has had.
func (g *Game) Controller(id ObjectID) (p PlayerID, ok bool) {
	if !g.objects.Known(id) {
		return 0, false
	}
	return g.controller(id), true
}

// characteristics returns the object's characteristics, the only way the engine reads them ([layers.Layers.Characteristics]).
func (g *Game) characteristics(id ObjectID) layers.Characteristics {
	return g.layers.Characteristics((*layerInput)(g), id)
}

// characteristicsIn returns the characteristics the object has in the state, or would have ([layers.Layers.CharacteristicsIn]).
func (g *Game) characteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return g.layers.CharacteristicsIn((*layerInput)(g), id, st)
}

// controller returns the player who controls the object (108.4), the only way the engine reads it ([layers.Layers.Controller]).
func (g *Game) controller(id ObjectID) PlayerID { return g.layers.Controller((*layerInput)(g), id) }

// IsGoaded reports whether the object is goaded (701.15b); false for an ID no object has had.
// The designation of an object that has changed zones is dropped as the batch closes (400.7), so the object itself is asked about.
func (g *Game) IsGoaded(id ObjectID) bool {
	return g.effects.isGoaded((*effectsPort)(g), id)
}

// hasKeyword reports whether the object has the keyword ability (702).
func (g *Game) hasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layerInput)(g), id, k)
}

// totalToxic returns the total toxic value of the object (702.164b).
func (g *Game) totalToxic(id ObjectID) int {
	c := g.characteristics(id)
	return c.TotalToxic()
}

// colorsOf returns the colors of the object (105.2): of a spell, or of the source of an ability.
func (g *Game) colorsOf(id ObjectID) model.Colors {
	return g.objectWith(id, g.characteristics(id)).Colors()
}

// isCreature reports whether the object is a creature (302).
func (g *Game) isCreature(id ObjectID) bool { return g.characteristics(id).Types.Has(CardTypeCreature) }

// hasZeroToughness reports whether the object is a creature with toughness 0 or less (704.5f).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroToughness(id ObjectID) bool {
	c := g.characteristics(id)
	return c.Types.Has(CardTypeCreature) && c.Toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroLoyalty(id ObjectID) bool {
	return g.characteristics(id).Types.Has(CardTypePlaneswalker) && g.objects.Object(id).Counters.Of(CounterKindLoyalty) <= 0
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func (g *Game) isLethallyDamaged(id ObjectID) bool {
	c := g.characteristics(id)
	o := g.objects.Object(id)
	return c.Types.Has(CardTypeCreature) && g.permanents.canBeDestroyed((*permanentsPort)(g), id) && (o.Damage() >= c.Toughness || o.Deathtouched())
}

// newCard is the old copy of [zoneChanges.newCard], which only their comparison calls until it is deleted with it.
func (g *Game) newCard(def *cardtext.Entry, owner PlayerID, commander bool) CardID {
	c := objects.NewCard(def, owner, commander)
	for _, f := range def.Faces() { // any face it may have up on the stack or the battlefield (712.6e), or as a form (601.3e), has abilities that may trigger
		g.triggers.noteTriggers(&c, f)
	}
	return g.objects.AddCard(c)
}

// putCard is the old copy of [zoneChanges.putCard], which only their comparison calls until it is deleted with it.
func (g *Game) putCard(c CardID, z zone, controller PlayerID) ObjectID {
	return g.putObject(objects.Spec{Zone: z, Controller: controller, Card: c, EnteredTurn: g.turn.Number()})
}

// putAbility is the old copy of [zoneChanges.putAbility], which only their comparison calls until it is deleted with it.
func (g *Game) putAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
	return g.putObject(objects.Spec{Zone: zoneStack, Controller: controller, Source: source, Ability: ability, EnteredTurn: g.turn.Number(), SourceTurnedOver: g.objects.Object(source).TurnedOver()})
}

// putObject is the old copy of [zoneChanges.putObject], which only their comparison calls until it is deleted with it.
func (g *Game) putObject(o objects.Spec) ObjectID {
	o.Timestamp = g.layers.Tick()
	id := g.objects.Add(o)
	if o.Zone == zoneBattlefield {
		g.settling.layersChanged((*settlingPort)(g))
	}
	return id
}

// createToken is the old copy of [zoneChanges.createToken], which only their comparison calls until it is deleted with it.
func (g *Game) createToken(def *cardtext.Entry, controller PlayerID) ObjectID {
	c := g.newCard(def, controller, false)
	g.objects.MarkToken(c)
	id := g.objects.Add(objects.Spec{Zone: zoneNone, Controller: controller, Card: c, EnteredTurn: g.turn.Number(), Timestamp: g.layers.Tick()})
	return g.move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: controller}}).Became
}

// move is the old copy of [zoneChanges.move], which only their comparison calls until it is deleted with it.
func (g *Game) move(m objects.ZoneMove) model.LeftZone {
	p, ok := g.proposeMove(m)
	if !ok {
		return model.LeftZone{}
	}
	g.batch.begin()
	defer g.batch.end((*batchPort)(g))
	p.event = replacement.Replace((*replacementPort)(g), replacement.NewMoveProcess((*replacementPort)(g), p.event, m.Enters))
	return g.performMove(p)
}

// moveAll is the old copy of [zoneChanges.moveAll], which only their comparison calls until it is deleted with it.
func (g *Game) moveAll(ms []objects.ZoneMove) []model.LeftZone {
	if len(ms) == 0 {
		return nil
	}
	given := func(i int) bool {
		return slices.ContainsFunc(ms[:i], func(o objects.ZoneMove) bool { return o.ID == ms[i].ID })
	}
	g.batch.begin()
	defer g.batch.end((*batchPort)(g))
	proposed := make([]proposedMove, len(ms))
	events := make([]replacement.Process[model.ProposedMove], len(ms))
	for i, m := range ms {
		if p, ok := g.proposeMove(m); ok && !given(i) {
			proposed[i], events[i] = p, replacement.NewMoveProcess((*replacementPort)(g), p.event, m.Enters)
		}
	}
	replacement.ReplaceAll((*replacementPort)(g), events)
	together := movingTogether(proposed)
	g.knowTogether(together)
	moved := make([]model.LeftZone, 0, len(ms))
	for i := range proposed {
		switch {
		case proposed[i].m.ID != 0:
			proposed[i].event = events[i].Event
			moved = append(moved, g.performMove(proposed[i]))
		case !given(i):
			moved = append(moved, model.LeftZone{})
		}
	}
	g.objects.ForgetThoseThatStayed(together)
	return moved
}

// movingTogether returns the objects of a batch of zone changes that move, which leave their zones together, so that each is known as it was with all of them still there
// (608.2h, 603.10a).
func movingTogether(proposed []proposedMove) []ObjectID {
	var ids []ObjectID
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			ids = append(ids, proposed[i].m.ID)
		}
	}
	return ids
}

// proposedMove is a zone change that would happen (614.6): the move to make, the zone its object is in, and the event the replacement effects modify.
type proposedMove struct {
	m     objects.ZoneMove
	from  zone
	event model.ProposedMove
}

// proposeMove is the old copy of [zoneChanges.proposeMove], which only their comparison calls until it is deleted with it.
func (g *Game) proposeMove(m objects.ZoneMove) (proposedMove, bool) {
	id := m.ID
	if !g.objects.Exists(id) || g.objects.Object(id).Zone == zonePhasedOut && !m.OfPhasedOut {
		return proposedMove{}, false
	}
	from := g.objects.Object(id).Zone
	if from != zoneNone && from != zoneBattlefield && g.objects.IsToken(id) {
		return proposedMove{}, false
	}
	event := model.ProposedMove{Object: id, From: objects.SeenZone(from), To: m.Enters.Zone, Controller: g.layers.ControllerIn((*layerInput)(g), id, m.Enters.Zone, m.Enters.Controller), Tapped: m.Tapped, Bottom: m.Bottom}
	return proposedMove{m: m, from: from, event: event}, true
}

// performMove is the old copy of [zoneChanges.performMove], which only their comparison calls until it is deleted with it.
func (g *Game) performMove(pm proposedMove) model.LeftZone {
	m, from, p := pm.m, pm.from, pm.event
	id, seen, to := m.ID, objects.SeenZone(from), p.To
	m.Enters.Zone, m.Enters.Controller = to, p.Controller
	if to != zoneBattlefield && to != zoneStack {
		m.Enters, m.Cast = layers.ObjectState{Zone: to, Controller: g.objects.Owner(id)}, objects.CastRecord{} // 108.4a, 400.3, 400.7
	}
	if left, enters := g.attachment.attachingAsItEnters((*attachmentPort)(g), &m); !enters {
		return left
	}
	if to == zoneBattlefield && p.AsCopy != nil {
		m.Enters.CopiedFace = g.copiedFace(p.AsCopy)
	}
	if to == zoneBattlefield && g.objects.IsCopy(id) {
		g.objects.BecomeToken(id) // 608.3f: a copy of a permanent spell becomes a token as it is put onto the battlefield
	}
	g.takeOut(id)
	if from == zoneNone && to != zoneBattlefield {
		return model.LeftZone{} // 111.5: a token that doesn't enter the battlefield isn't created
	}
	o := objects.Spec{ObjectState: m.Enters, Cast: m.Cast, Card: g.objects.Object(id).Card(), EnteredTurn: g.turn.Number()}
	if to == zoneBattlefield {
		o.Tapped = p.Tapped
	}
	moved := g.putObject(o)
	if o.CopiedFace != nil {
		g.triggers.noteTriggers(g.objects.Card(o.Card), o.CopiedFace)
	}
	if to == zoneLibrary && p.Bottom {
		g.objects.PutOnBottom(moved) // 401.4
	}
	if to == zoneBattlefield {
		g.entersWithCounters(moved, p.Counters)
	}
	if m.AttachTo != 0 {
		g.attachment.attach((*attachmentPort)(g), moved, m.AttachTo) // 303.4b, 701.3a; only a permanent is attached, so an Aura going elsewhere attaches to nothing; what can't be attached enters unattached (301.5e, 303.4h). It ticks the clock again (613.7e), harmless: the Aura only receives a later timestamp than it entered with, before anything reads it
	}
	left := model.LeftZone{Object: id, Became: moved, From: seen, To: to}
	if from != zoneNone {
		g.batch.record((*batchPort)(g), left) // a token being created leaves nothing
	}
	g.batch.record((*batchPort)(g), model.EnteredZone{Object: moved, Was: id, From: seen, To: to})
	return left
}

// entersWithCounters is the old copy of [zoneChanges.entersWithCounters], which only their comparison calls until it is deleted with it.
func (g *Game) entersWithCounters(id ObjectID, c model.Counters) {
	if f := g.layers.FaceUp((*layerInput)(g), id); f.Types.Has(CardTypePlaneswalker) {
		n := f.Loyalty
		if g.hasKeyword(id, KeywordCompleated) {
			n -= compleatedLoyalty * g.objects.Object(id).Cast().LifeSymbols
		}
		c = c.With(CounterKindLoyalty, c.Of(CounterKindLoyalty)+n)
	}
	if !c.IsZero() {
		g.counters.putCountersOn((*countersPort)(g), g.controller(id), id, c)
	}
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// removeObject is the old copy of [zoneChanges.removeObject], which only their comparison calls until it is deleted with it.
func (g *Game) removeObject(id ObjectID) {
	from := g.objects.Object(id).Zone
	g.batch.begin() // it leaves and the event is recorded as one
	defer g.batch.end((*batchPort)(g))
	g.takeOut(id)
	g.batch.record((*batchPort)(g), model.LeftZone{Object: id, From: objects.SeenZone(from)})
}

// takeOut is the old copy of [zoneChanges.takeOut], which only their comparison calls until it is deleted with it.
func (g *Game) takeOut(id ObjectID) {
	if g.objects.Object(id).Zone == zoneNone {
		g.objects.Remove(id)
		return
	}
	if o := g.objects.Object(id); o.Ability() == nil && o.LastKnown == nil { // one that leaves with others is known already ([Game.knowTogether])
		g.know(id)
	}
	g.objects.Remove(id)
	if g.objects.Object(id).Zone == zoneBattlefield {
		g.combat.RemoveFromCombat(id)
		g.batch.hostLeft(id)
		g.settling.layersChanged((*settlingPort)(g))
	}
}

// know is the old copy of [zoneChanges.know], which only their comparison calls until it is deleted with it.
func (g *Game) know(id ObjectID) { g.knowAs(id, g.characteristics(id)) }

// knowAs is the old copy of [zoneChanges.knowAs], which only their comparison calls until it is deleted with it.
func (g *Game) knowAs(id ObjectID, c layers.Characteristics) {
	if z := g.objects.Object(id).Zone; z == zoneBattlefield {
		g.objects.SetController(id, g.controller(id))
	} else if z == zonePhasedOut {
		g.objects.SetController(id, g.layers.PhasedOutController((*layerInput)(g), id))
	}
	g.objects.KeepLastKnownOf(id, c)
}

// knowTogether is the old copy of [zoneChanges.knowTogether], which only their comparison calls until it is deleted with it.
func (g *Game) knowTogether(ids []ObjectID) {
	var eachRoom, tabledRoom [4]ObjectID // most batches are a few objects: no allocation for them
	each, tabled := eachRoom[:0], tabledRoom[:0]
	for _, id := range ids {
		if o := g.objects.Object(id); o.Ability() == nil && o.Zone != zoneNone && o.LastKnown == nil {
			if o.Zone == zoneBattlefield || g.layers.Alone((*layerInput)(g), id, o.ObjectState) {
				each = append(each, id)
			} else {
				tabled = append(tabled, id)
			}
		}
	}
	var table []layers.Row
	if len(tabled) > 0 {
		table = g.layers.Table((*layerInput)(g), tabled) // before a permanent's controller is written down
	}
	for _, id := range each {
		g.know(id)
	}
	for _, id := range tabled {
		c := *layers.RowOf(table, id).Characteristics
		if g.recomputes(&g.sampled.together) {
			g.recomputeTogether(id, c)
		}
		g.knowAs(id, c)
	}
}

// setTapped is the old copy of [zoneChanges.setTapped], which only their comparison calls until it is deleted with it.
func (g *Game) setTapped(id ObjectID, tapped bool) {
	defer g.settling.changingLayers((*settlingPort)(g))() // an effect's filter may read it
	g.objects.SetTapped(id, tapped)
}

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *objects.Object {
	if perm := g.objects.Permanent(id); perm != nil && g.controller(id) == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.objects.Battlefield() {
		if g.controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
