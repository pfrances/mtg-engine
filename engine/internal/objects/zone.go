package objects

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// ZoneNone is where a token is as it is created (111.1), before it is put into a zone: no zone, so that it enters as any object does.
const ZoneNone model.Zone = 0

// ZonePhasedOut is the zone of a phased-out permanent as far as the game can tell: none. Phased out is a status (110.5), which [Object.Phased] details;
// the zone is how the engine says that the permanent is treated as though it doesn't exist (702.26b), as [ZoneNone] says it of a token being created.
// The glossary recalls that "Phased-out" was a zone in older versions of the rules. The permanent is still on the battlefield, as the same object, with its counters,
// its status and what is attached to it (702.26d), but what reads the battlefield, its list or the zone of an object, doesn't see it, whichever rule or effect looks:
// [Table.Permanent] is nil for it, the table says it is a card, and the layers read no control effect for it, as no effect applies to a phased-out permanent (702.26b).
// No [model.ZoneSet] holds it, as 1<<8 overflows the set's uint8, so that no reader of a set of zones, such as the zones an ability functions in (113.6), sees it either;
// and it never reaches a card: [SeenZone] reports it as no zone.
// Only the rules that mention phased-out permanents, and the game's state (clone, fingerprint), read [Table.PhasedOut]: phasing in (502.1, 702.26n), the cleanup step (514.2),
// a player leaving the game (702.26k, 800.4a), and the control effects noted as the game settles. Besides them, the layers name it, as a phased-out permanent's characteristics
// are still a permanent's (702.26d, 208.3), and the referee's reads, which read the permanent on the battlefield, under the control it phases in under (702.26d).
// Phasing moves a permanent between the two with no zone change (702.26d): it records no event, so nothing triggers on it leaving or entering.
const ZonePhasedOut = layers.ZonePhasedOut

// SeenZone returns the zone the rules and the cards see an object in, z being the one it is in: no zone for a phased-out permanent (702.26b), which is treated as though it doesn't exist.
func SeenZone(z model.Zone) model.Zone {
	if z == ZonePhasedOut {
		return ZoneNone
	}
	return z
}
