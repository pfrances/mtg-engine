package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule120_6_LethalDamageIsWhatTheToughnessLeavesAfterTheDamageMarked checks 120.6, 702.2c: marked damage counts towards it, none is left once it reaches the toughness,
// and from a source with deathtouch 1 is enough.
func TestRule120_6_LethalDamageIsWhatTheToughnessLeavesAfterTheDamageMarked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		toughness, marked int
		deathtouch        bool
		want              int
	}{
		{name: "undamaged", toughness: 3, want: 3},
		{name: "damaged", toughness: 3, marked: 1, want: 2},
		{name: "damaged_beyond_toughness", toughness: 3, marked: 5},
		{name: "deathtouch", toughness: 3, deathtouch: true, want: 1},
		{name: "deathtouch_nothing_left", toughness: 3, marked: 3, deathtouch: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.LethalDamage(tc.toughness, tc.marked, tc.deathtouch); got != tc.want {
				t.Errorf("LethalDamage(%d, %d, %t) = %d, want %d", tc.toughness, tc.marked, tc.deathtouch, got, tc.want)
			}
		})
	}
}
