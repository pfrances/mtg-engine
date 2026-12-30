package layers

import (
	"cmp"

	"mtg-engine/internal/cardtext"
)

// Stamp is an effect's place in the order its layer applies the effects in (613.7). The effects of characteristic-defining abilities apply first (613.3, 613.4a),
// then the others by timestamp, then, for a static ability's effect, by the timestamp of the effect that granted the ability or, a stored copy effect, created it, 0 if it is printed. A static ability's effect
// has its object's timestamp, or that effect's if it is later (613.7a), so that an object's own static abilities apply before those granted to it at the same timestamp,
// which apply in the order they were granted, as their relative order remains (613.7a). At equal values, a static ability's effect applies before what its object's
// cast made it and its keyword counters.
//
// The copy an object entered as (707.5) is made with no timestamp, so that it applies before any copy effect a resolution creates; one for a duration is a stored effect,
// with the timestamp it takes as the permanent enters (613.7b).
//
// Two effects are equal only if they have the same timestamp and are both static abilities' (an object's own, or those one effect granted to several objects,
// whose timestamp is the grant's, 613.7a) or both what casting or copying made objects: a bestowed Aura (702.103b), or the copies several entered as.
// The rules order them no further; they apply in the order they are generated, a stable sort keeping it: an object's own static abilities in the order printed,
// and the effects of several objects in the order of the rows of the table, the battlefield's order.
// The order is thus the same in every game that comes to the same state, which replay needs.
type Stamp struct {
	at, grantedAt cardtext.Timestamp
	// characteristicDefining reports whether the effect is a characteristic-defining ability's (604.3).
	characteristicDefining bool
	// made reports whether the effect is what its object's cast or copy made it, or one of its keyword counters, rather than a static ability's.
	made bool
}

// EffectStamp returns the stamp of a stored continuous effect, a resolution's or that of one entering as a copy for a duration, created at the timestamp (613.7b).
func EffectStamp(at cardtext.Timestamp) Stamp { return Stamp{at: at} }

// madeStamp returns the stamp of what its cast or copy made an object with the timestamp, or of its keyword counters with theirs (613.7c).
func madeStamp(at cardtext.Timestamp) Stamp { return Stamp{at: at, made: true} }

// StaticStamp returns the stamp of the effect of a static ability of an object with the timestamp, granted, or created by a copy effect, at grantedAt, 0 if it is printed (613.7a).
func StaticStamp(object, grantedAt cardtext.Timestamp, characteristicDefining bool) Stamp {
	return Stamp{characteristicDefining: characteristicDefining, at: max(object, grantedAt), grantedAt: grantedAt}
}

// GrantedAt returns the timestamp of the effect that granted the static ability whose effect this is, or created it, a copy effect's; 0 for a printed one (613.7a).
func (a Stamp) GrantedAt() cardtext.Timestamp { return a.grantedAt }

// Compare orders the stamps as their effects apply: a negative number if a's applies first.
func (a Stamp) Compare(b Stamp) int {
	return cmp.Or(firstIf(a.characteristicDefining, b.characteristicDefining), cmp.Compare(a.at, b.at), cmp.Compare(a.grantedAt, b.grantedAt), firstIf(!a.made, !b.made))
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
func byStamp(a, b layeredEffect) int { return a.stamp.Compare(b.stamp) }
