package engine

import "slices"

// zonePhasedOut is the zone of a phased-out permanent as far as the game can tell: none. Phased out is a status (110.5), which [Game.IsPhasedOut] and [object.phased] are;
// the zone is how the engine says that the permanent is treated as though it doesn't exist (702.26b), as [zoneNone] says it of a token being created.
// The glossary recalls that "Phased-out" was a zone in older versions of the rules. The permanent is still on the battlefield, as the same object, with its counters,
// its status and what is attached to it (702.26d), but what reads the battlefield, its list or the zone of an object, doesn't see it, whichever rule or effect looks:
// [Game.permanent] is nil for it, [Game.kind] says it is a card, and [Game.controller] reads no layer for it, as no effect applies to a phased-out permanent (702.26b).
// No [model.ZoneSet] holds it, as 1<<8 overflows the set's uint8, so that no reader of a set of zones, such as the zones an ability functions in (113.6), sees it either;
// and it never reaches a card: [seenZone] reports it as no zone.
// Only the rules that mention phased-out permanents, and the game's state (clone, fingerprint), read [Game.phasedOut]: phasing in (502.1, 702.26n), the cleanup step (514.2),
// a player leaving the game (702.26k, 800.4a), and the control effects noted as the game settles ([Game.noteControlChanges]). Besides them, only the referee's reads name it,
// [Game.IsPhasedOut] and [Game.Object], which reads the permanent on the battlefield, under the control it phases in under (702.26d).
// Phasing moves a permanent between the two with no zone change (702.26d): it records no event, so nothing triggers on it leaving or entering.
const zonePhasedOut zone = zoneCommand + 1

// seenZone returns the zone the rules and the cards see an object in, z being the one it is in: no zone for a phased-out permanent (702.26b), which is treated as though it doesn't exist.
func seenZone(z zone) zone {
	if z == zonePhasedOut {
		return zoneNone
	}
	return z
}

// phasedOutStatus is what a phased-out permanent keeps of how it phased out (702.26a, 702.26g); the zero value for any other object.
type phasedOutStatus struct {
	// under is the player who controlled it as it phased out (702.26d).
	under PlayerID
	// inUntapStepOf is the player during whose untap step it phases in (502.1): under, until that player leaves the game and passes it on to the player whose untap step
	// comes next after their turn would have begun (702.26n).
	inUntapStepOf PlayerID
	// indirectly reports whether it phased out with the permanent it is attached to, with which alone it phases in (702.26g-h). One whose host has left the game stays
	// phased out, as 702.26g has it phase in with its host alone.
	indirectly bool
}

// IsPhasedOut reports whether the permanent is phased out (702.26b, 110.5); false for an object that isn't on the battlefield and for an ID no object has had,
// and for a phased-out permanent that has ceased to exist, as when its owner left the game (702.26k), which [Game.Object] reads as it last was, phased out.
func (g *Game) IsPhasedOut(id ObjectID) bool {
	return g.exists(id) && g.objects[id].zone == zonePhasedOut
}

// PhaseOut has the permanents among the objects phase out at once (702.26b); see [Game.phaseOut].
func (r *resolution) PhaseOut(ids ...ObjectID) { r.g.phaseOut(ids) }

// phaseOut has the permanents phase out (702.26b), all at once, under the control of the player who controls each, and with them, indirectly, what is attached to them,
// and to what is (702.26g), one that phases out both ways phasing out indirectly (702.26h). Each is removed from combat (506.4). An object that isn't a permanent is left out.
func (g *Game) phaseOut(ids []ObjectID) {
	var out []ObjectID
	for _, id := range ids {
		if g.permanent(id) != nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return
	}
	for i := 0; i < len(out); i++ {
		for _, a := range g.battlefield {
			if g.objects[a].attachedTo == out[i] && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	under := make([]PlayerID, len(out)) // read before any phases out, as the controller of each is read from the layers of the battlefield
	for i, id := range out {
		under[i] = g.controller(id)
	}
	defer g.changingLayers()()
	g.battlefield = slices.DeleteFunc(g.battlefield, func(id ObjectID) bool { return slices.Contains(out, id) })
	for i, id := range out {
		o := &g.objects[id]
		o.phased = phasedOutStatus{under: under[i], inUntapStepOf: under[i], indirectly: slices.Contains(out, o.attachedTo)}
		o.zone = zonePhasedOut
		g.combat.removeFromCombat(id)
		g.phasedOut = append(g.phasedOut, id)
	}
}

// phaseIn has the phased-out permanents phase in (702.26c), all at once, and with them those that phased out indirectly with them (702.26g), still attached.
// Each takes its place again among the permanents in the order they entered the battlefield, which phasing isn't (702.26d). One that phased out directly while attached
// to an object that has since left the battlefield phases in unattached (702.26i), without triggering what triggers on a permanent becoming unattached (702.26j).
func (g *Game) phaseIn(ids []ObjectID) {
	in := slices.Clone(ids)
	for i := 0; i < len(in); i++ {
		for _, a := range g.phasedOut {
			if o := &g.objects[a]; o.phased.indirectly && o.attachedTo == in[i] {
				in = append(in, a)
			}
		}
	}
	defer g.changingLayers()()
	g.phasedOut = slices.DeleteFunc(g.phasedOut, func(id ObjectID) bool { return slices.Contains(in, id) })
	for _, id := range in {
		o := &g.objects[id]
		o.phased = phasedOutStatus{}
		o.zone = zoneBattlefield
		at, _ := slices.BinarySearch(g.battlefield, id) // the order the permanents entered the battlefield in is that of their IDs, as each enters as a new object
		g.battlefield = slices.Insert(g.battlefield, at, id)
	}
	for _, id := range in {
		if host := g.objects[id].attachedTo; host != 0 && !g.exists(host) {
			g.unattach(id)
		}
	}
}

// phaseInUnder has the permanents that phase in during player p's untap step, as it begins (502.1), phase in: those that phased out directly under their control, or that a player
// who left the game passed on to them (702.26n), with what phased out indirectly with them.
// TODO(702.26a): the permanents with phasing p controls phase out at the same time; no card of the catalog has phasing.
func (g *Game) phaseInUnder(p PlayerID) {
	var in []ObjectID
	for _, id := range g.phasedOut {
		if o := &g.objects[id]; o.phased.inUntapStepOf == p && !o.phased.indirectly {
			in = append(in, id)
		}
	}
	if len(in) > 0 {
		g.phaseIn(in)
	}
}

// phaseInAfterLeft has the permanents phased out under the control of player left, who has left the game, phase in during the untap step of player next,
// which is the next one after left's turn would have begun (702.26n).
func (g *Game) phaseInAfterLeft(left, next PlayerID) {
	for _, id := range g.phasedOut {
		if o := &g.objects[id]; o.phased.inUntapStepOf == left {
			o.phased.inUntapStepOf = next
		}
	}
}

// phasedOutOf returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own left,
// which [Game.leave] exiles (800.4a, 702.26n): those that phased out under their control and that they control by default, the player they entered the battlefield under. One that
// phased out under another player's control, such as one a third player's Control Magic gave them and that phased out with it, isn't theirs.
func (g *Game) phasedOutOf(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.phasedOut {
		if o := &g.objects[id]; o.phased.under == p && o.controller == p { // raw on purpose: a phased-out permanent is under no effect's control (702.26d)
			ids = append(ids, id)
		}
	}
	return ids
}
