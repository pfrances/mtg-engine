package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule202_3_TheManaValueIsTheTotalOfTheManaInTheCost checks 202.3: each mana symbol of the cost adds 1 whatever its color, {C} included,
// and generic mana adds its amount.
func TestRule202_3_TheManaValueIsTheTotalOfTheManaInTheCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cost model.ManaCost
		want int
	}{
		{name: "generic_and_colored", cost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorBlue: 2}}, want: 5},
		{name: "colorless_symbol", cost: model.ManaCost{Symbols: model.Mana{model.ColorColorless: 2}}, want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.cost.ManaValue(); got != tc.want {
				t.Errorf("ManaValue() of %+v = %d, want %d", tc.cost, got, tc.want)
			}
		})
	}
}

// TestRule107_3a_EachXIsGenericManaOfTheAnnouncedValue checks 107.3a: once 3 is announced, {X}{X}{G} is {6}{G}.
func TestRule107_3a_EachXIsGenericManaOfTheAnnouncedValue(t *testing.T) {
	t.Parallel()

	cost := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, X: 2}
	want := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 6}
	if got := cost.WithX(3); got != want {
		t.Errorf("WithX(3) of {X}{X}{G} = %+v, want %+v", got, want)
	}
}

// TestRule601_2f_AddingCostsKeepsTheManaOfBoth checks 601.2f: a total cost has the mana symbols, the generic mana and the {X} of each cost added to it,
// and the costs added stay as they were.
func TestRule601_2f_AddingCostsKeepsTheManaOfBoth(t *testing.T) {
	t.Parallel()

	first := model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Phyrexian: model.Mana{model.ColorBlue: 1}, Generic: 2, X: 1}
	second := model.ManaCost{Symbols: model.Mana{model.ColorRed: 1, model.ColorColorless: 1}, Phyrexian: model.Mana{model.ColorBlue: 1}, Generic: 3, X: 1}
	firstBefore, secondBefore := first, second

	want := model.ManaCost{Symbols: model.Mana{model.ColorRed: 2, model.ColorColorless: 1}, Phyrexian: model.Mana{model.ColorBlue: 2}, Generic: 5, X: 2}
	if got := first.Plus(second); got != want {
		t.Errorf("Plus() = %+v, want %+v", got, want)
	}
	if first != firstBefore || second != secondBefore {
		t.Errorf("Plus() left the costs added as %+v and %+v, want %+v and %+v", first, second, firstBefore, secondBefore)
	}
}

// TestRule609_4b_ManaSpentAsThoughPaysOtherSymbols checks 609.4b, 107.4c: mana of any color pays a colored symbol but not {C}, mana of any type pays both,
// and a player with no such effect pays neither with any mana.
func TestRule609_4b_ManaSpentAsThoughPaysOtherSymbols(t *testing.T) {
	t.Parallel()

	const none, anyColor, anyType = model.SpendAsThough(0), model.SpendAsThoughAnyColor, model.SpendAsThoughAnyType
	tests := []struct {
		name   string
		spend  model.SpendAsThough
		symbol model.Color
		want   bool
	}{
		{name: "as_it_is_colored", spend: none, symbol: model.ColorWhite},
		{name: "as_it_is_colorless", spend: none, symbol: model.ColorColorless},
		{name: "any_color_colored", spend: anyColor, symbol: model.ColorWhite, want: true},
		{name: "any_color_colorless", spend: anyColor, symbol: model.ColorColorless},
		{name: "any_type_colored", spend: anyType, symbol: model.ColorWhite, want: true},
		{name: "any_type_colorless", spend: anyType, symbol: model.ColorColorless, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.spend.AnyManaPays(tc.symbol); got != tc.want {
				t.Errorf("SpendAsThough(%d).AnyManaPays(%v) = %t, want %t", tc.spend, tc.symbol, got, tc.want)
			}
		})
	}
}
