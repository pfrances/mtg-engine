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

// IsOwned reports whether each player has their own zone of this kind, which holds only the cards they own (400.1, 404.2, 408.1).
func (z Zone) IsOwned() bool {
	switch z {
	case ZoneLibrary, ZoneHand, ZoneGraveyard, ZoneCommand:
		return true
	case ZoneBattlefield, ZoneStack, ZoneExile:
		return false
	default:
		return false
	}
}

// ZoneSet is a set of zones, such as those an ability functions in (113.6); its zero value is the empty set.
type ZoneSet uint8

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
