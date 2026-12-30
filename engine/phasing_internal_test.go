package engine

import (
	"testing"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// TestZonePhasedOutIsInNoZoneSet checks that no [model.ZoneSet] can hold [objects.ZonePhasedOut], which is what keeps a phased-out permanent out of every reader of a set of zones,
// such as the zones an ability functions in (113.6): a wider ZoneSet must exclude it some other way. It checks that the game lists it once for all players, as [objects.Table.Listed] does.
func TestZonePhasedOutIsInNoZoneSet(t *testing.T) {
	t.Parallel()

	if s := model.NewZoneSet(objects.ZonePhasedOut); s != 0 || model.EveryZone.Has(objects.ZonePhasedOut) {
		t.Errorf("NewZoneSet(zonePhasedOut) = %b, EveryZone.Has(zonePhasedOut) = %t, want no set to hold it", s, model.EveryZone.Has(objects.ZonePhasedOut))
	}
	if objects.ListedByOwner(objects.ZonePhasedOut) {
		t.Errorf("ListedByOwner(objects.ZonePhasedOut) = true, want false: the phased-out permanents are one list, g.world.Objects.PhasedOut()")
	}
}
