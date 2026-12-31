package choosing_test

import (
	"testing"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// TestSameTellsChoicesApartByTheOpponentsOfTheirOptions checks that two choices whose options are of other opponents aren't the same choice, as what may be chosen
// together differs (#491).
func TestSameTellsChoicesApartByTheOpponentsOfTheirOptions(t *testing.T) {
	t.Parallel()

	of := func(opponents ...model.PlayerID) *choices.Choice { return &choices.Choice{Opponents: opponents} }

	if !choosing.Same(of(1, 2), of(1, 2)) {
		t.Error("Same(opponents [1 2], opponents [1 2]) = false, want true")
	}
	if choosing.Same(of(1, 2), of(1, 1)) {
		t.Error("Same(opponents [1 2], opponents [1 1]) = true, want false")
	}
}

// TestRule702_122a_OptionsAreLegalOnlyIfTheirNumbersReachTheLeastTotal checks 702.122a, 107.1b: of options chosen for a least total, their numbers, negative ones too, add up to it or more.
func TestRule702_122a_OptionsAreLegalOnlyIfTheirNumbersReachTheLeastTotal(t *testing.T) {
	t.Parallel()

	c := &choices.Choice{Least: 1, Most: 3, LeastTotal: 3, Options: []choices.Option{{Number: 2}, {Number: 1}, {Number: -1}}}
	for name, tc := range map[string]struct {
		chosen []int
		want   bool
	}{
		"the total":                  {chosen: []int{0, 1}, want: true},
		"below it":                   {chosen: []int{0}},
		"a negative one brings down": {chosen: []int{0, 1, 2}},
	} {
		if got := choosing.Legal(c, tc.chosen); got != tc.want {
			t.Errorf("%s: Legal(%v) = %t, want %t", name, tc.chosen, got, tc.want)
		}
	}
	if choosing.Same(c, &choices.Choice{Least: 1, Most: 3, LeastTotal: 2, Options: c.Options}) {
		t.Error("Same() of choices with another least total = true, want false")
	}
}
