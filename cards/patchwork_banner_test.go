package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPatchworkBannerPumpsOnlyTheCreaturesOfTheTypeChosen checks "Creatures you control of the chosen type get +1/+1.".
func TestPatchworkBannerPumpsOnlyTheCreaturesOfTheTypeChosen(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Patchwork Banner", "Grizzly Bears", "Merfolk of the Pearl Trident"})
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Merfolk of the Pearl Trident", Owner: 1, EnteredUnder: 1})
	g := mustGameChoosingAt(t, naming("Merfolk"), start)
	mustCastAndResolve(t, g, "Patchwork Banner")

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")
	bears, merfolk := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").ID
	if b, m := mustObject(t, g, bears).Power, mustObject(t, g, merfolk).Power; b != 2 || m != 2 {
		t.Errorf("Power of the Bears and the Merfolk = %d, %d, want 2, 2", b, m)
	}
	if got := mustObject(t, g, mustPermanentNamed(t, g, 1, "Merfolk of the Pearl Trident").ID).Power; got != 1 {
		t.Errorf("Power of the opponent's Merfolk = %d, want 1", got)
	}
}
