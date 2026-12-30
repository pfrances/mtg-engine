package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule202_2d_AHybridManaSymbolIsBothItsColors checks 202.2d, 107.4e, 903.4: each of the ten hybrid symbols gives the card both of its colors, to it and to its color identity.
func TestRule202_2d_AHybridManaSymbolIsBothItsColors(t *testing.T) {
	t.Parallel()

	const w, u, b, r, g = model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen
	tests := []struct {
		symbol model.HybridSymbol
		text   string
		halves [2]model.Color
	}{
		{model.HybridSymbolWU, "{W/U}", [2]model.Color{w, u}},
		{model.HybridSymbolWB, "{W/B}", [2]model.Color{w, b}},
		{model.HybridSymbolUB, "{U/B}", [2]model.Color{u, b}},
		{model.HybridSymbolUR, "{U/R}", [2]model.Color{u, r}},
		{model.HybridSymbolBR, "{B/R}", [2]model.Color{b, r}},
		{model.HybridSymbolBG, "{B/G}", [2]model.Color{b, g}},
		{model.HybridSymbolRG, "{R/G}", [2]model.Color{r, g}},
		{model.HybridSymbolRW, "{R/W}", [2]model.Color{r, w}},
		{model.HybridSymbolGW, "{G/W}", [2]model.Color{g, w}},
		{model.HybridSymbolGU, "{G/U}", [2]model.Color{g, u}},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			t.Parallel()

			if got := tc.symbol.String(); got != tc.text {
				t.Errorf("String() = %q, want %q", got, tc.text)
			}
			if got := tc.symbol.Halves(); got != tc.halves {
				t.Errorf("Halves() = %v, want %v", got, tc.halves)
			}
			var card model.CopiableValues
			card.ManaCost.Hybrid[tc.symbol] = 1
			want := model.NewColors(tc.halves[:]...)
			if got := card.ManaCost.Colors(); got != want {
				t.Errorf("Colors() = %b, want %b", got, want)
			}
			if got := model.Permanent(card).ColorIdentity(); got != want {
				t.Errorf("ColorIdentity() = %b, want %b", got, want)
			}
		})
	}
}

// TestRule202_3f_AHybridManaSymbolOfTwoColorsAddsOneToTheManaValue checks 202.3f: the largest component of a symbol of two colors is 1, so {1}{W/B}{W/B} has mana value 3,
// and adding costs (601.2f) keeps the symbols of both.
func TestRule202_3f_AHybridManaSymbolOfTwoColorsAddsOneToTheManaValue(t *testing.T) {
	t.Parallel()

	lurrus := model.ManaCost{Generic: 1, Hybrid: model.HybridMana{model.HybridSymbolWB: 2}}
	if got := lurrus.ManaValue(); got != 3 {
		t.Errorf("ManaValue() of {1}{W/B}{W/B} = %d, want 3", got)
	}
	sum := lurrus.Plus(model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWB: 1, model.HybridSymbolGU: 1}})
	want := model.ManaCost{Generic: 1, Hybrid: model.HybridMana{model.HybridSymbolWB: 3, model.HybridSymbolGU: 1}}
	if sum != want {
		t.Errorf("Plus() = %+v, want %+v", sum, want)
	}
}
