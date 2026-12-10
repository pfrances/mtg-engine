package engine

import "cmp"

// timestamp is a place in the game's one order of timestamps (613.7), which [Game.tick] gives: an object receives one as it enters a zone (613.7d)
// and a new one as it becomes attached (613.7e) or transforms (613.7g) ([Game.restamp]), and will as it turns face up or face down (613.7f) once face-down exists (#125);
// a counter as it is put on an object (613.7c); a continuous effect as a resolution creates it (613.7b). 0 is earlier than every timestamp given:
// the grant of a printed ability ([held].grantedAt).
type timestamp int

// tick returns a new timestamp, later than every one given before: the one clock of the game.
func (g *Game) tick() timestamp {
	g.clock++
	return g.clock
}

// restamp has the permanent receive a new timestamp (613.7e, 613.7g; 613.7f once face-down exists, #125). The effects of its static abilities have it as well, or keep the later one of the effect that granted
// each, in the same relative order (613.7a): see [staticStamp]. Its caller opens the bracket of a change of what the layers read ([Game.changingLayers]).
func (g *Game) restamp(id ObjectID) { g.objects[id].timestamp = g.tick() }

// stamp is an effect's place in the order its layer applies the effects in (613.7). The effects of characteristic-defining abilities apply first (613.3, 613.4a),
// then the others by timestamp, then, for a static ability's effect, by the timestamp of the effect that granted the ability, 0 if it is printed. A static ability's effect
// has its object's timestamp, or the grant's if that is later (613.7a), so that an object's own static abilities apply before those granted to it at the same timestamp,
// which apply in the order they were granted, as their relative order remains (613.7a). At equal values, a static ability's effect applies before what its object's
// cast made it and its keyword counters.
//
// Two effects are equal only if they have the same timestamp and are both static abilities' (an object's own, or those one effect granted to several objects,
// whose timestamp is the grant's, 613.7a) or both what an object's cast and copy made it (its bestowed Aura, 702.103b, and the copy it entered as, 707.5, which have its timestamp).
// The rules order them no further; they apply in the order they are generated, a stable sort keeping it: an object's own static abilities in the order printed,
// what its cast made it before what it copies, and the effects of several objects in the order of the rows of the table, the battlefield's order.
// The order is thus the same in every game that comes to the same state, which replay needs.
type stamp struct {
	at, grantedAt timestamp
	// cda reports whether the effect is a characteristic-defining ability's (604.3).
	cda bool
	// made reports whether the effect is what its object's cast or copy made it, or one of its keyword counters, rather than a static ability's.
	made bool
}

// effectStamp returns the stamp of a continuous effect a resolution created at the timestamp (613.7b).
func effectStamp(at timestamp) stamp { return stamp{at: at} }

// madeStamp returns the stamp of what its cast or copy made an object with the timestamp, or of its keyword counters with theirs (613.7c).
func madeStamp(at timestamp) stamp { return stamp{at: at, made: true} }

// staticStamp returns the stamp of the effect of a static ability of an object with the timestamp, granted at grantedAt, 0 if it is printed (613.7a).
func staticStamp(object, grantedAt timestamp, cda bool) stamp {
	return stamp{cda: cda, at: max(object, grantedAt), grantedAt: grantedAt}
}

// compare orders the stamps as their effects apply: a negative number if a's applies first.
func (a stamp) compare(b stamp) int {
	return cmp.Or(firstIf(a.cda, b.cda), cmp.Compare(a.at, b.at), cmp.Compare(a.grantedAt, b.grantedAt), firstIf(!a.made, !b.made))
}

// firstIf orders two effects by a property that the one that has it applies first with: a negative number if only a has it.
func firstIf(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}

// byStamp orders the effects as their layers apply them (613.7).
func byStamp(a, b layeredEffect) int { return a.stamp.compare(b.stamp) }
