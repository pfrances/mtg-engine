package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// A player leaving the game (800.4), which the state-based actions do as a player loses (104.3).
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
	sbaBatch
	Leave(p PlayerID)
	EndEffectsOfLeaving(p PlayerID)
	LayersChanged()
}

// departingObjects is how the objects of a leaving player leave with them or are exiled (800.4a).
type departingObjects interface {
	KnowTogether(ids []ObjectID) // 608.2h
	RemoveObject(id ObjectID)
	Move(m objects.ZoneMove) model.LeftZone
}

// leaving is what a player leaving the game asks.
type leaving interface {
	leavingCollecting
	controlledReading
	quitting
	departingObjects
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
func (s *stateBasedActions) leave(g leaving, p PlayerID) {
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
