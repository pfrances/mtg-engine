package model_test

import (
	"fmt"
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
