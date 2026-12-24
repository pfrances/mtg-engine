package model

// Zone is a zone of the game (400.1).
type Zone int

const (
	ZoneLibrary Zone = iota + 1
	ZoneHand
	ZoneBattlefield
	ZoneGraveyard
	ZoneStack
	ZoneExile
	ZoneCommand
)

// IsShared reports whether all players share the zone: the battlefield, the stack, exile and the command zone.
// Each player has their own library, hand and graveyard, which hold only the cards they own (400.1, 400.3).
func (z Zone) IsShared() bool {
	switch z {
	case ZoneBattlefield, ZoneStack, ZoneExile, ZoneCommand:
		return true
	case ZoneLibrary, ZoneHand, ZoneGraveyard:
		return false
	default:
		return false
	}
}

// isHidden reports whether the players can't all see the cards in the zone: a library or a hand (400.2).
func (z Zone) isHidden() bool { return z == ZoneLibrary || z == ZoneHand }

// ZoneSet is a set of zones, such as those an ability functions in (113.6); its zero value is the empty set.
type ZoneSet uint8

// EveryZone is the set of every zone (400.1).
const EveryZone ZoneSet = 1<<(ZoneCommand+1) - 1<<ZoneLibrary

// NewZoneSet returns the set of the zones.
func NewZoneSet(zones ...Zone) ZoneSet {
	var s ZoneSet
	for _, z := range zones {
		s |= 1 << z
	}
	return s
}

// Has reports whether the set holds the zone.
func (s ZoneSet) Has(z Zone) bool { return s&(1<<z) != 0 }
