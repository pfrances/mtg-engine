package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// A player leaving the game (800.4), which the state-based actions do as a player loses (104.3), and the exile of what a player who left would be left controlling,
// which settling asks for as the effect that gave it ends (800.4c). Neither is a state-based action (800.4a, 800.4c). The mechanic keeps nothing: what leaves is the objects' and the players'.
// It asks the game for each thing that is another's, through the interfaces below.

// leavingCollecting is what finding the objects a leaving player owns asks (800.4a).
type leavingCollecting interface {
	sharedZoneReading
	ownedZoneReading
	Battlefield() []ObjectID
	PhasedOut() []ObjectID // the phased-out permanents
	IsAbility(id ObjectID) bool
	Owner(id ObjectID) PlayerID
}

// phasedControlReading is what telling which phased-out permanents a player controls asks (702.26n).
type phasedControlReading interface {
	PhasedOut() []ObjectID
	PhasedOutController(id ObjectID) PlayerID // the one it would phase in under (702.26d)
}

// controlledReading is what finding what a leaving player still controls asks (800.4a).
type controlledReading interface {
	phasedControlReading
	Controller(id ObjectID) PlayerID
	ControlledBy(p PlayerID) []ObjectID // the permanents, in the order they entered the battlefield
}

// quitting is how a player leaves their seat and what they gave ends (800.4a).
type quitting interface {
	leavingBatch
	Leave(p PlayerID)
	EndEffectsOfLeaving(p PlayerID)
	LayersChanged()
}

// leavingBatch is how what leaves with a player is bracketed, as one event (800.4a).
type leavingBatch interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
}

// exilingObjects is how objects are exiled together (800.4a, 800.4c).
type exilingObjects interface {
	KnowTogether(ids []ObjectID) // 608.2h
	Move(m objects.ZoneMove) model.LeftZone
}

// departingObjects is how the objects of a leaving player leave with them or are exiled (800.4a).
type departingObjects interface {
	exilingObjects
	RemoveObject(id ObjectID)
}

// playerLeaving is what a player leaving the game asks (800.4a).
type playerLeaving interface {
	leavingCollecting
	controlledReading
	quitting
	departingObjects
}

// leftControl is what telling who would be left controlling a permanent asks (800.4c).
type leftControl interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	IsPhasedOut(id ObjectID) bool
	Controller(id ObjectID) PlayerID
	PhasedOutController(id ObjectID) PlayerID // the one it would phase in under (702.26d)
	HasLeft(p PlayerID) bool
}

// leftControlExiling is what exiling what left players control asks (800.4c).
type leftControlExiling interface {
	leftControl
	exilingObjects
}

// leaving is players leaving the game, and the exile of what one who left would be left controlling.
type leaving struct{}

// leave has the players who leave the game at once leave it (800.4), as soon as they lose it (104.3). Following 800.4a for each:
//   - at once, every object they own leaves the game with them, wherever it is, even a permanent another player controls, and the effects of resolutions that give them
//     control of objects end ([leftGame]), so a permanent they stole that way goes back to the player it was controlled by before. What leaves is known as it was before
//     those effects ended (608.2h). A static ability's control effect, as that of a Control Magic they control but don't own, gives nothing once they have left
//     (the layers' modify), so the permanent goes back too;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled, all together: the permanents and spells they control but don't own (Hostage Taker's card, cast from exile),
//     phased-out ones too (702.26n, [leaving.phasedOutControlledBy]).
//
// Phased-out permanents they own leave with them (702.26k); what phased out indirectly with one of them, and that another player owns, stays phased out (702.26g).
//
// A permanent that leaves the battlefield leaves combat too (506.4).
// TODO(#370): the players leave one after the other, so what a later one owns is known as the earlier one's leaving left it, where 704.8 has it known as before any of them left.
func (l leaving) leave(g playerLeaving, leavers []PlayerID) {
	for _, p := range leavers {
		l.leaveOne(g, p)
	}
}

// leaveOne has player p leave the game, as [leaving.leave] tells.
func (l leaving) leaveOne(g playerLeaving, p PlayerID) {
	g.BeginSimultaneous() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	defer func() {
		g.LayersChanged()
		g.EndSimultaneous()
	}()
	var owned []ObjectID
	for _, id := range slices.Concat(g.Library(p), g.Hand(p), g.Graveyard(p), g.CommandZone(p), g.Battlefield(), g.PhasedOut(), g.Stack(), g.Exiled()) { // phased-out permanents too (702.26k)
		if !g.IsAbility(id) && g.Owner(id) == p {
			owned = append(owned, id)
		}
	}
	g.KnowTogether(owned) // they leave together, each as it was with the others there and the effects that end with them still in force (608.2h)
	g.Leave(p)
	g.EndEffectsOfLeaving(p)
	g.LayersChanged() // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone
	for _, id := range owned {
		g.RemoveObject(id)
	}
	for _, id := range slices.Clone(g.Stack()) {
		if g.IsAbility(id) && g.Controller(id) == p {
			g.RemoveObject(id)
		}
	}

	permanents, phasedOut := g.ControlledBy(p), l.phasedOutControlledBy(g, p) // only permanents they don't own are left
	var spells []ObjectID
	for _, id := range g.Stack() { // only spells they don't own are left
		if g.Controller(id) == p {
			spells = append(spells, id)
		}
	}
	l.exileTogether(g, permanents, phasedOut, spells)
}

// phasedOutControlledBy returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own
// left, which [leaving.leave] exiles (800.4a, 702.26n): those that no effect in force gives to another player, so that they phase in under p, the player they entered the battlefield
// under, whoever they phased out under. One that a third player's Control Magic, still in force, gave them and that phased out with it isn't theirs ([layers.Layers.PhasedOutController]).
func (leaving) phasedOutControlledBy(g phasedControlReading, p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.PhasedOut() {
		if g.PhasedOutController(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// exileWhatLeftPlayersControl exiles each permanent of those an effect gave a player, as the game last settled (was), that a player who has left the game controls now (800.4c):
// the effect that gave it ended, none other gives it to a player in the game, and the player it entered the battlefield under has left.
// 800.4a ended the effects the player controlled the permanents with, and removed the objects they owned, but a permanent they didn't own that another player controlled stays
// with that player until their effect ends. A phased-out one it ends for is exiled too if it would phase in under that player (702.26n). They are exiled together, once each is found.
// TODO(#374): each is known as controlled by the player who left, where 800.4b and 800.4c have it be the one who had it until the effect ended, c.by.
func (l leaving) exileWhatLeftPlayersControl(g leftControlExiling, was []controlled) {
	var exiled, phasedOut []ObjectID
	for _, c := range was {
		switch {
		case g.IsPermanent(c.id) && g.HasLeft(g.Controller(c.id)):
			exiled = append(exiled, c.id)
		case g.IsPhasedOut(c.id) && g.HasLeft(g.PhasedOutController(c.id)): // it would phase in under the player who left (702.26n)
			phasedOut = append(phasedOut, c.id)
		}
	}
	l.exileTogether(g, exiled, phasedOut, nil)
}

// exileTogether exiles the permanents, the phased-out ones and the spells at once, each known as it was with the others there (608.2h).
func (leaving) exileTogether(g exilingObjects, permanents, phasedOut, spells []ObjectID) {
	g.KnowTogether(slices.Concat(permanents, phasedOut, spells))
	for _, id := range permanents {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
	for _, id := range phasedOut {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}, OfPhasedOut: true}) // nothing triggers on it leaving (702.26k), as it comes from no zone
	}
	for _, id := range spells {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
}

// leave has player p leave the game (800.4), as soon as they lose it (104.3). Following 800.4a:
//   - at once, every object they own leaves the game with them, wherever it is, even a permanent another player controls, and the effects of resolutions that give them
//     control of objects end ([leftGame]), so a permanent they stole that way goes back to the player it was controlled by before. What leaves is known as it was before
//     those effects ended (608.2h). A static ability's control effect, as that of a Control Magic they control but don't own, gives nothing once they have left
//     (the layers' modify), so the permanent goes back too;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled, all together: the permanents and spells they control but don't own (Hostage Taker's card, cast from exile),
//     phased-out ones too (702.26n, [stateBasedActions.phasedOutControlledBy]).
//
// Phased-out permanents they own leave with them (702.26k); what phased out indirectly with one of them, and that another player owns, stays phased out (702.26g).
//
// A permanent that leaves the battlefield leaves combat too (506.4).
func (s *stateBasedActions) leave(g playerLeaving, p PlayerID) {
	g.BeginSimultaneous() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	defer func() {
		g.LayersChanged()
		g.EndSimultaneous()
	}()
	var owned []ObjectID
	for _, id := range slices.Concat(g.Library(p), g.Hand(p), g.Graveyard(p), g.CommandZone(p), g.Battlefield(), g.PhasedOut(), g.Stack(), g.Exiled()) { // phased-out permanents too (702.26k)
		if !g.IsAbility(id) && g.Owner(id) == p {
			owned = append(owned, id)
		}
	}
	g.KnowTogether(owned) // they leave together, each as it was with the others there and the effects that end with them still in force (608.2h)
	g.Leave(p)
	g.EndEffectsOfLeaving(p)
	g.LayersChanged() // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone
	for _, id := range owned {
		g.RemoveObject(id)
	}
	for _, id := range slices.Clone(g.Stack()) {
		if g.IsAbility(id) && g.Controller(id) == p {
			g.RemoveObject(id)
		}
	}

	permanents, phasedOut := g.ControlledBy(p), s.phasedOutControlledBy(g, p) // only permanents they don't own are left
	var spells []ObjectID
	for _, id := range g.Stack() { // only spells they don't own are left
		if g.Controller(id) == p {
			spells = append(spells, id)
		}
	}
	g.KnowTogether(slices.Concat(permanents, phasedOut, spells)) // they are exiled together (608.2h)
	for _, id := range permanents {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
	for _, id := range phasedOut {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}, OfPhasedOut: true}) // nothing triggers on it leaving (702.26k), as it comes from no zone
	}
	for _, id := range spells {
		g.Move(objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
}

// phasedOutControlledBy returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own
// left, which [stateBasedActions.leave] exiles (800.4a, 702.26n): those that no effect in force gives to another player, so that they phase in under p, the player they entered the battlefield
// under, whoever they phased out under. One that a third player's Control Magic, still in force, gave them and that phased out with it isn't theirs ([layers.Layers.PhasedOutController]).
func (*stateBasedActions) phasedOutControlledBy(g phasedControlReading, p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.PhasedOut() {
		if g.PhasedOutController(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
