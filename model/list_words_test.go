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

// TestAListHasAnyOfTheElementsOfAnotherItShares checks that one element in common is enough, and that an empty list has none to share (issue 181, ADR 0004).
func TestAListHasAnyOfTheElementsOfAnotherItShares(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		list, other []string
		want        bool
	}{
		{name: "one_in_common", list: []string{"Elf", "Druid"}, other: []string{"Wizard", "Druid"}, want: true},
		{name: "none_in_common", list: []string{"Elf"}, other: []string{"Wizard"}},
		{name: "other_empty", list: []string{"Elf"}},
		{name: "list_empty", other: []string{"Elf"}},
		{name: "both_empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.ListOf(tc.list...).HasAny(model.ListOf(tc.other...)); got != tc.want {
				t.Errorf("ListOf(%v).HasAny(ListOf(%v)) = %t, want %t", tc.list, tc.other, got, tc.want)
			}
		})
	}
}
