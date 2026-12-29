package choosing_test

import (
	"testing"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// TestSameTellsChoicesApartByTheOwnersOfTheirOptions checks that two choices whose options have other owners aren't the same choice, as what may be chosen
// together differs (#491).
func TestSameTellsChoicesApartByTheOwnersOfTheirOptions(t *testing.T) {
	t.Parallel()

	of := func(owners ...model.PlayerID) *choosing.Choice { return &choosing.Choice{Owners: owners} }

	if !choosing.Same(of(1, 2), of(1, 2)) {
		t.Error("Same(owners [1 2], owners [1 2]) = false, want true")
	}
	if choosing.Same(of(1, 2), of(1, 1)) {
		t.Error("Same(owners [1 2], owners [1 1]) = true, want false")
	}
}
