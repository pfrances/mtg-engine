package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule400_7_WhatLeftItsZoneBecameANewObjectOrNone checks 400.7: of objects that left their zone, those that became an object give it, in order.
func TestRule400_7_WhatLeftItsZoneBecameANewObjectOrNone(t *testing.T) {
	t.Parallel()

	left := []model.LeftZone{{Object: 1, Became: 11}, {Object: 2}, {Object: 3, Became: 13}}
	if got, want := model.Became(left), []model.ObjectID{11, 13}; !slices.Equal(got, want) {
		t.Errorf("Became() = %v, want %v", got, want)
	}
}
