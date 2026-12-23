package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestLayoutOfEachConstructor checks (issue 119) that each constructor of a card says its layout: it is what the engine reads to tell a split card, never cast as itself (709.3),
// from a nonmodal double-faced card, whose back face is cast only transformed (712.8a), and from the others. Each card is the real one the constructor makes.
func TestLayoutOfEachConstructor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		want model.Layout
	}{
		{name: "normal", card: "Timeline Culler", want: model.LayoutNormal},
		{name: "split", card: "Far // Away", want: model.LayoutSplit},
		{name: "adventurer", card: "Bonecrusher Giant", want: model.LayoutAdventurer},
		{name: "prototype", card: "Phyrexian Fleshgorger", want: model.LayoutPrototype},
		{name: "modal_double_faced", card: "Shatterskull Smashing", want: model.LayoutModalDoubleFaced},
		{name: "nonmodal_double_faced", card: "Lunarch Veteran", want: model.LayoutNonmodalDoubleFaced},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := oracleCardNamed(t, tc.card).Layout(); got != tc.want {
				t.Errorf("Layout() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestLayoutSaysHowItsCardIsCast checks 709.3, 712.8a: a split card is never cast as itself and a nonmodal double-faced card's back face is cast only transformed.
func TestLayoutSaysHowItsCardIsCast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		layout                                model.Layout
		castAsItself, backFaceTransformedOnly bool
	}{
		{model.LayoutNormal, true, false},
		{model.LayoutSplit, false, false},
		{model.LayoutAdventurer, true, false},
		{model.LayoutPrototype, true, false},
		{model.LayoutModalDoubleFaced, true, false},
		{model.LayoutNonmodalDoubleFaced, true, true},
	}
	for _, tc := range tests {
		if tc.layout.CastAsItself() != tc.castAsItself || tc.layout.BackFaceTransformedOnly() != tc.backFaceTransformedOnly {
			t.Errorf("%v: CastAsItself, BackFaceTransformedOnly = %t, %t, want %t, %t",
				tc.layout, tc.layout.CastAsItself(), tc.layout.BackFaceTransformedOnly(), tc.castAsItself, tc.backFaceTransformedOnly)
		}
	}
}
