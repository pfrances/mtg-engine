package engine

import (
	"testing"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// TestZonePhasedOutIsInNoZoneSet checks that no [model.ZoneSet] can hold [zonePhasedOut], which is what keeps a phased-out permanent out of every reader of a set of zones,
// such as the zones an ability functions in (113.6): a wider ZoneSet must exclude it some other way. It checks that the game lists it once for all players, as [objects.Table.Listed] does.
func TestZonePhasedOutIsInNoZoneSet(t *testing.T) {
	t.Parallel()

	if s := model.NewZoneSet(zonePhasedOut); s != 0 || model.EveryZone.Has(zonePhasedOut) {
		t.Errorf("NewZoneSet(zonePhasedOut) = %b, EveryZone.Has(zonePhasedOut) = %t, want no set to hold it", s, model.EveryZone.Has(zonePhasedOut))
	}
	if objects.ListedByOwner(zonePhasedOut) {
		t.Errorf("ListedByOwner(zonePhasedOut) = true, want false: the phased-out permanents are one list, g.objects.PhasedOut()")
	}
}

// TestRule702_26i_AnEquipmentPhasesInUnattachedOnceItsCreatureIsGone checks 702.26i: Colossus Hammer phased out directly, and the creature it equipped left
// the battlefield meanwhile: it is unattached as it phases in, before state-based actions are checked.
func TestRule702_26i_AnEquipmentPhasesInUnattachedOnceItsCreatureIsGone(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	hammer := PutOntoBattlefield(g, 0, "Colossus Hammer")
	if !Attach(g, hammer, bears) {
		t.Fatalf("Attach(Colossus Hammer, Grizzly Bears) = false, want true")
	}
	Simultaneously(g, func() { g.phasing.phaseOut((*phasingPort)(g), []ObjectID{hammer}) })
	PutIntoGraveyard(g, bears)

	g.phasing.phaseIn((*phasingPort)(g), []ObjectID{hammer})

	if got := g.AttachedTo(hammer); got != 0 {
		t.Errorf("AttachedTo(Colossus Hammer) as it phased in = %d, want 0", got)
	}
}
