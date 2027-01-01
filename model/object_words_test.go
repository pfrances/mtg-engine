package model_test

import (
	"cmp"
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule202_3a_AnObjectWithoutAManaCostHasManaValue0 checks 202.3a: Forest has no mana cost.
func TestRule202_3a_AnObjectWithoutAManaCostHasManaValue0(t *testing.T) {
	t.Parallel()

	forest := model.Object{Characteristics: cardNamed(t, "Forest").Characteristics, Zone: model.ZoneBattlefield}
	if got := forest.ManaValue(); got != 0 {
		t.Errorf("ManaValue() of Forest = %d, want 0", got)
	}
}

// TestRule202_3e_XCountsInTheManaValueOnlyOnTheStack checks 202.3e: with 3 announced, an {X}{X}{G} spell has mana value 7, and the same characteristics 1 in any other zone.
func TestRule202_3e_XCountsInTheManaValueOnlyOnTheStack(t *testing.T) {
	t.Parallel()

	cost := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, X: 2}
	tests := []struct {
		name string
		zone model.Zone
		want int
	}{
		{name: "stack", zone: model.ZoneStack, want: 7},
		{name: "battlefield", zone: model.ZoneBattlefield, want: 1},
		{name: "hand", zone: model.ZoneHand, want: 1},
		{name: "graveyard", zone: model.ZoneGraveyard, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			o := model.Object{ManaCost: cost, Zone: tc.zone, X: 3}
			if got := o.ManaValue(); got != tc.want {
				t.Errorf("ManaValue() with X announced as 3 = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule202_3b_ATransformedObjectHasTheManaValueOfItsFrontFacesCost checks 202.3b: a back face, which has no mana cost, is counted with the front face's.
func TestRule202_3b_ATransformedObjectHasTheManaValueOfItsFrontFacesCost(t *testing.T) {
	t.Parallel()

	back := model.Object{Zone: model.ZoneBattlefield, Transformed: true, FrontCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorWhite: 2}}}
	if got := back.ManaValue(); got != 5 {
		t.Errorf("ManaValue() of a back face whose front costs {3}{W}{W} = %d, want 5", got)
	}
}

// TestRule202_3d_ASplitCardHasTheManaValueOfBothHalvesCombined checks 202.3d, 709.4b: off the stack, Far // Away, {1}{U} and {2}{B}, has mana value 5,
// and each half, as it is cast, its own.
func TestRule202_3d_ASplitCardHasTheManaValueOfBothHalvesCombined(t *testing.T) {
	t.Parallel()

	card := oracleCardNamed(t, "Far // Away")
	if got := card.Front().ManaCost.ManaValue(); got != 5 {
		t.Errorf("ManaValue() of Far // Away = %d, want 5", got)
	}
	type form struct {
		form      model.Form
		manaValue int
	}
	var got []form
	for _, f := range card.Forms() {
		got = append(got, form{f.Form, f.Values.ManaCost.ManaValue()})
	}
	want := []form{{model.FormLeftHalf, 2}, {model.FormRightHalf, 3}, {model.FormFused, 5}}
	byForm := func(a, b form) int { return cmp.Compare(a.form, b.form) }
	slices.SortFunc(got, byForm)
	slices.SortFunc(want, byForm)
	if !slices.Equal(got, want) {
		t.Errorf("mana values of the forms of Far // Away = %v, want %v", got, want)
	}
}
