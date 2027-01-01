package model_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestKeywordCounterKindsGiveTheirKeyword checks 122.1b, issue 84: each kind of keyword counter names the keyword it gives, and no other kind of counter names one.
func TestKeywordCounterKindsGiveTheirKeyword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind   model.CounterKind
		want   model.Keyword
		wantOK bool
	}{
		{kind: model.CounterKindFlying, want: model.KeywordFlying, wantOK: true},
		{kind: model.CounterKindFirstStrike, want: model.KeywordFirstStrike, wantOK: true},
		{kind: model.CounterKindDoubleStrike, want: model.KeywordDoubleStrike, wantOK: true},
		{kind: model.CounterKindDeathtouch, want: model.KeywordDeathtouch, wantOK: true},
		{kind: model.CounterKindHaste, want: model.KeywordHaste, wantOK: true},
		{kind: model.CounterKindHexproof, want: model.KeywordHexproof, wantOK: true},
		{kind: model.CounterKindIndestructible, want: model.KeywordIndestructible, wantOK: true},
		{kind: model.CounterKindLifelink, want: model.KeywordLifelink, wantOK: true},
		{kind: model.CounterKindMenace, want: model.KeywordMenace, wantOK: true},
		{kind: model.CounterKindReach, want: model.KeywordReach, wantOK: true},
		{kind: model.CounterKindTrample, want: model.KeywordTrample, wantOK: true},
		{kind: model.CounterKindVigilance, want: model.KeywordVigilance, wantOK: true},
		{kind: model.CounterKindPlusOnePlusOne},
		{kind: model.CounterKindMinusOneMinusOne},
		{kind: model.CounterKindPoison},
		{kind: model.CounterKindCharge},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprint(tc.kind), func(t *testing.T) {
			t.Parallel()

			got, ok := tc.kind.Keyword()
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("CounterKind(%d).Keyword() = %v, %t, want %v, %t", tc.kind, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// TestCountersWithSetsTheNumberOfAKind checks the counters' API (issue 109): With sets how many counters of a kind there are, removes the kind at 0 or less (107.1b),
// and leaves the counters it is called on as they were, which objects and their clones share.
func TestCountersWithSetsTheNumberOfAKind(t *testing.T) {
	t.Parallel()

	type counter struct {
		kind model.CounterKind
		n    int
	}
	two := model.CountersOf(model.CounterKindPlusOnePlusOne, 2)
	both := two.With(model.CounterKindMinusOneMinusOne, 1)
	tests := []struct {
		name string
		got  model.Counters
		want []counter
	}{
		{name: "none", got: model.CountersOf(model.CounterKindPoison, -1)},
		{name: "more", got: two.With(model.CounterKindPlusOnePlusOne, 3), want: []counter{{model.CounterKindPlusOnePlusOne, 3}}},
		{name: "another_kind_before", got: both, want: []counter{{model.CounterKindMinusOneMinusOne, 1}, {model.CounterKindPlusOnePlusOne, 2}}},
		{name: "another_kind_after", got: two.With(model.CounterKindSlime, 1), want: []counter{{model.CounterKindPlusOnePlusOne, 2}, {model.CounterKindSlime, 1}}},
		{name: "zero", got: two.With(model.CounterKindPlusOnePlusOne, 0)},
		{name: "fewer_than_zero", got: both.With(model.CounterKindPlusOnePlusOne, -1), want: []counter{{model.CounterKindMinusOneMinusOne, 1}}},
		{name: "one_of_each", got: two.With(model.CounterKindCharge, 5).OneOfEach(), want: []counter{{model.CounterKindPlusOnePlusOne, 1}, {model.CounterKindCharge, 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []counter
			for kind, n := range tc.got.All() {
				got = append(got, counter{kind, n})
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("All() = %v, want %v", got, tc.want)
			}
			if got, want := tc.got.IsZero(), len(tc.want) == 0; got != want {
				t.Errorf("IsZero() = %t, want %t", got, want)
			}
			for _, c := range tc.want {
				if n := tc.got.Of(c.kind); n != c.n {
					t.Errorf("Of(%d) = %d, want %d", c.kind, n, c.n)
				}
			}
		})
	}
	if n := two.Of(model.CounterKindPlusOnePlusOne); n != 2 {
		t.Errorf("Of(+1/+1) of the counters With was called on = %d, want 2", n)
	}
	both.With(model.CounterKindPlusOnePlusOne, 0)
	if n := both.Of(model.CounterKindPlusOnePlusOne); n != 2 {
		t.Errorf("Of(+1/+1) of the counters With removed +1/+1 from = %d, want 2", n)
	}
	if n := both.Of(model.CounterKindMinusOneMinusOne); n != 1 {
		t.Errorf("Of(-1/-1) of the counters With removed +1/+1 from = %d, want 1", n)
	}
}

// TestRule701_34a_ProliferatingAddsNothingWhereThereAreNoCounters checks 701.34a: one of each kind there is at least one of, which is none for no counters.
func TestRule701_34a_ProliferatingAddsNothingWhereThereAreNoCounters(t *testing.T) {
	t.Parallel()

	if got := (model.Counters{}).OneOfEach(); !got.IsZero() {
		t.Errorf("OneOfEach() of no counters = %+v, want none", got)
	}
}

// TestCountersOfAKindThereIsNoneOfAre0 checks that a kind there is no counter of counts 0, beside other kinds or alone (122.1, issue 109).
func TestCountersOfAKindThereIsNoneOfAre0(t *testing.T) {
	t.Parallel()

	poison := model.CountersOf(model.CounterKindPoison, 2)
	if got := poison.Of(model.CounterKindCharge); got != 0 {
		t.Errorf("Of(charge) of poison counters = %d, want 0", got)
	}
	if got := (model.Counters{}).Of(model.CounterKindPoison); got != 0 {
		t.Errorf("Of(poison) of no counters = %d, want 0", got)
	}
}

// TestRangingOverCountersCanStop checks that a range over the counters may stop before their last kind (issue 109).
func TestRangingOverCountersCanStop(t *testing.T) {
	t.Parallel()

	both := model.CountersOf(model.CounterKindPoison, 2).With(model.CounterKindCharge, 1)
	var got []model.CounterKind
	for kind := range both.All() {
		got = append(got, kind)
		break
	}
	if want := []model.CounterKind{model.CounterKindPoison}; !slices.Equal(got, want) {
		t.Errorf("All() gave %v to a range that stops at the first, want %v", got, want)
	}
}
