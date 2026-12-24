package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule609_4a_TheBroaderWayOfSpendingManaApplies checks 609.4a, 609.4b: when two effects let a player spend mana as though, both apply, so the broader one says how they may:
// any type allows all any color does, and either allows more than none.
func TestRule609_4a_TheBroaderWayOfSpendingManaApplies(t *testing.T) {
	t.Parallel()

	const none, color, typ = model.SpendAsThough(0), model.SpendAsThoughAnyColor, model.SpendAsThoughAnyType
	tests := []struct {
		s, t, want model.SpendAsThough
	}{
		{s: none, t: none, want: none},
		{s: none, t: color, want: color},
		{s: color, t: none, want: color},
		{s: color, t: typ, want: typ},
		{s: typ, t: color, want: typ},
		{s: typ, t: none, want: typ},
	}
	for _, tc := range tests {
		if got := tc.s.Or(tc.t); got != tc.want {
			t.Errorf("SpendAsThough(%d).Or(%d) = %d, want %d", tc.s, tc.t, got, tc.want)
		}
	}
}

// TestRule605_1a_AddsManaTapsForTheManaItSays checks 605.1a, 107.5: "{T}: Add [mana]" is a mana ability whose cost is {T} and that adds that mana each time.
func TestRule605_1a_AddsManaTapsForTheManaItSays(t *testing.T) {
	t.Parallel()

	mana := model.Mana{model.ColorColorless: 5} // Chromatic Orrery
	got := model.AddsMana(mana)
	if got.Cost != (model.Cost{Tap: true}) || got.Kind != model.ManaAbilityKindFixed || got.Mana != mana || got.Amount != nil {
		t.Errorf("AddsMana() = %+v, want {T}: Add %v, once", got, mana)
	}
}
