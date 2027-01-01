package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestNothingChangesAList checks that a list is a copy of what it is built from.
func TestNothingChangesAList(t *testing.T) {
	t.Parallel()

	elems := []int{1, 2}
	l := model.ListOf(elems...)
	elems[0] = 3

	if got, want := slices.Collect(l.All), []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("All = %v, want %v", got, want)
	}
}
