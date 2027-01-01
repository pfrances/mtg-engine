package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestNumbersHoldTheNumbersTheirWordsName checks the set a rule about casting names mana values with (202.3, issue 181), zero being even and the zero Numbers holding none.
func TestNumbersHoldTheNumbersTheirWordsName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		set  model.Numbers
		want []int // those of 0 to 6 it holds
	}{
		{name: "zero_value", set: model.Numbers{}},
		{name: "at_least", set: model.AtLeast(4), want: []int{4, 5, 6}},
		{name: "at_most", set: model.AtMost(2), want: []int{0, 1, 2}},
		{name: "equal", set: model.Equal(3), want: []int{3}},
		{name: "even", set: model.Even(), want: []int{0, 2, 4, 6}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []int
			for n := range 7 {
				if tc.set.Has(n) {
					got = append(got, n)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Has() holds %v of 0 to 6, want %v", got, tc.want)
			}
		})
	}
}

// TestPastItsBoundANumbersDependsOnlyOnParity checks what lets the engine try a few values of X for all of them (601.3a, issue 181): past Bound, n is in the set
// if and only if n+2 is.
func TestPastItsBoundANumbersDependsOnlyOnParity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		set  model.Numbers
	}{
		{name: "zero_value", set: model.Numbers{}},
		{name: "at_least", set: model.AtLeast(4)},
		{name: "at_most", set: model.AtMost(5)},
		{name: "equal", set: model.Equal(7)},
		{name: "even", set: model.Even()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for n := tc.set.Bound() + 1; n <= tc.set.Bound()+20; n++ {
				if got, want := tc.set.Has(n+2), tc.set.Has(n); got != want {
					t.Errorf("Has(%d) = %t, want %t as Has(%d), past Bound() = %d", n+2, got, want, n, tc.set.Bound())
				}
			}
		})
	}
}
