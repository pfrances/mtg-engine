package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestMasterOfEtheriumIsAsBigAsTheArtifactsOfItsController checks "Master of Etherium's power and toughness are each equal to the number of artifacts you control.":
// itself among them, an opponent's not.
func TestMasterOfEtheriumIsAsBigAsTheArtifactsOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Master of Etherium", "Sol Ring", "Forest"), engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1})...))

	if got := powerToughness(t, g, "Master of Etherium"); got != [2]int{2, 2} {
		t.Errorf("Master of Etherium is %v, want [2 2]", got)
	}
}

// TestMasterOfEtheriumPumpsOtherArtifactCreaturesOfItsController checks "Other artifact creatures you control get +1/+1.": it is 2/2 by itself and Silver Myr.
func TestMasterOfEtheriumPumpsOtherArtifactCreaturesOfItsController(t *testing.T) {
	t.Parallel()

	assertOtherArtifactCreaturesYouControlGetPlusOnePlusOne(t, "Master of Etherium", [2]int{2, 2})
}
