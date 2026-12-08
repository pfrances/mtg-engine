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

	two := model.CountersOf(model.CounterKindPlusOnePlusOne, 2)
	tests := []struct {
		name string
		got  model.Counters
		want []model.Counter
	}{
		{name: "none", got: model.CountersOf(model.CounterKindPoison, -1)},
		{name: "more", got: two.With(model.CounterKindPlusOnePlusOne, 3), want: []model.Counter{{Kind: model.CounterKindPlusOnePlusOne, N: 3}}},
		{name: "another kind before", got: two.With(model.CounterKindMinusOneMinusOne, 1),
			want: []model.Counter{{Kind: model.CounterKindMinusOneMinusOne, N: 1}, {Kind: model.CounterKindPlusOnePlusOne, N: 2}}},
		{name: "another kind after", got: two.With(model.CounterKindSlime, 1),
			want: []model.Counter{{Kind: model.CounterKindPlusOnePlusOne, N: 2}, {Kind: model.CounterKindSlime, N: 1}}},
		{name: "zero", got: two.With(model.CounterKindPlusOnePlusOne, 0)},
		{name: "fewer than zero", got: two.With(model.CounterKindMinusOneMinusOne, 1).With(model.CounterKindPlusOnePlusOne, -1),
			want: []model.Counter{{Kind: model.CounterKindMinusOneMinusOne, N: 1}}},
		{name: "one of each", got: two.With(model.CounterKindCharge, 5).OneOfEach(),
			want: []model.Counter{{Kind: model.CounterKindPlusOnePlusOne, N: 1}, {Kind: model.CounterKindCharge, N: 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []model.Counter
			for kind, n := range tc.got.All() {
				got = append(got, model.Counter{Kind: kind, N: n})
			}
			if !slices.Equal(got, tc.want) || tc.got.IsZero() != (len(tc.want) == 0) {
				t.Errorf("counters = %v, IsZero() = %t, want %v", got, tc.got.IsZero(), tc.want)
			}
			for _, c := range tc.want {
				if n := tc.got.Of(c.Kind); n != c.N {
					t.Errorf("Of(%d) = %d, want %d", c.Kind, n, c.N)
				}
			}
		})
	}
	if n := two.Of(model.CounterKindPlusOnePlusOne); n != 2 {
		t.Errorf("Of(+1/+1) of the counters With was called on = %d, want 2", n)
	}
}
