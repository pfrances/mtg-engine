package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
)

// leave has player p leave the game (800.4), as soon as they lose it (104.3). Following 800.4a:
//   - at once, every object they own leaves the game with them, wherever it is, even a permanent another player controls, and the effects of resolutions that give them
//     control of objects end ([leftGame]), so a permanent they stole that way goes back to the player it was controlled by before. What leaves is known as it was before
//     those effects ended (608.2h). A static ability's control effect, as that of a Control Magic they control but don't own, gives nothing once they have left
//     (the layers' modify), so the permanent goes back too;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled, all together: the permanents and spells they control but don't own (Hostage Taker's card, cast from exile),
//     phased-out ones too (702.26n, [Game.phasedOutControlledBy]).
//
// Phased-out permanents they own leave with them (702.26k); what phased out indirectly with one of them, and that another player owns, stays phased out (702.26g).
//
// A permanent that leaves the battlefield leaves combat too (506.4).
func (g *Game) leave(p PlayerID) {
	defer g.settling.changingLayers((*settlingPort)(g))() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	var owned []ObjectID
	for _, id := range slices.Concat(g.objects.Library(p), g.objects.Hand(p), g.objects.Graveyard(p), g.objects.CommandZone(p), g.objects.Battlefield(), g.objects.PhasedOut(), g.Stack(), g.objects.Exiled()) { // phased-out permanents too (702.26k)
		if !g.objects.IsAbility(id) && g.objects.Owner(id) == p {
			owned = append(owned, id)
		}
	}
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), owned) // they leave together, each as it was with the others there and the effects that end with them still in force (608.2h)
	g.players.Leave(p)
	g.effects.endAt((*effectsPort)(g), leftGame(p))
	g.settling.layersChanged((*settlingPort)(g)) // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone
	for _, id := range owned {
		g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
	}
	for _, id := range g.Stack() {
		if g.objects.IsAbility(id) && g.controller(id) == p {
			g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
		}
	}

	permanents, phasedOut := g.permanentsControlledBy(p), g.phasedOutControlledBy(p) // only permanents they don't own are left
	var spells []ObjectID
	for _, id := range g.Stack() { // only spells they don't own are left
		if g.controller(id) == p {
			spells = append(spells, id)
		}
	}
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), slices.Concat(permanents, phasedOut, spells)) // they are exiled together (608.2h)
	for _, id := range permanents {
		g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
	for _, id := range phasedOut {
		g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}, OfPhasedOut: true}) // nothing triggers on it leaving (702.26k), as it comes from no zone
	}
	for _, id := range spells {
		g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
	}
}

// phasedOutControlledBy returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own
// left, which [Game.leave] exiles (800.4a, 702.26n): those that no effect in force gives to another player, so that they phase in under p, the player they entered the battlefield
// under, whoever they phased out under. One that a third player's Control Magic, still in force, gave them and that phased out with it isn't theirs ([layers.Layers.PhasedOutController]).
func (g *Game) phasedOutControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.objects.PhasedOut() {
		if g.layers.PhasedOutController((*layerInput)(g), id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
