package engine

// zonePhasedOut is the zone of a phased-out permanent as far as the game can tell: none. Phased out is a status (110.5), which [Game.IsPhasedOut] and [object.phased] are;
// the zone is how the engine says that the permanent is treated as though it doesn't exist (702.26b), as [zoneNone] says it of a token being created.
// The glossary recalls that "Phased-out" was a zone in older versions of the rules. The permanent is still on the battlefield, as the same object, with its counters,
// its status and what is attached to it (702.26d), but what reads the battlefield, its list or the zone of an object, doesn't see it, whichever rule or effect looks:
// [objectTable.permanent] is nil for it, [objectTable.kind] says it is a card, and [layers.Layers.Controller] reads no layer for it, as no effect applies to a phased-out permanent (702.26b).
// No [model.ZoneSet] holds it, as 1<<8 overflows the set's uint8, so that no reader of a set of zones, such as the zones an ability functions in (113.6), sees it either;
// and it never reaches a card: [seenZone] reports it as no zone.
// Only the rules that mention phased-out permanents, and the game's state (clone, fingerprint), read [objectTable.phasedOut]: phasing in (502.1, 702.26n), the cleanup step (514.2),
// a player leaving the game (702.26k, 800.4a), and the control effects noted as the game settles ([settling.noteControlChanges]). Besides them, only the referee's reads name it,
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
	return g.phasing.isPhasedOut((*phasingPort)(g), id)
}

// PhaseOut has the permanents among the objects phase out at once (702.26b); see [phasing.phaseOut].
func (r *resolution) PhaseOut(ids ...ObjectID) { r.g.phasing.phaseOut((*phasingPort)(r.g), ids) }
