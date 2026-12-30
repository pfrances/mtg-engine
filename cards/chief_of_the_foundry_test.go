package cards_test

import "testing"

// TestChiefOfTheFoundryPumpsOtherArtifactCreaturesOfItsController checks "Other artifact creatures you control get +1/+1.".
func TestChiefOfTheFoundryPumpsOtherArtifactCreaturesOfItsController(t *testing.T) {
	t.Parallel()

	assertOtherArtifactCreaturesYouControlGetPlusOnePlusOne(t, "Chief of the Foundry", [2]int{2, 3})
}
