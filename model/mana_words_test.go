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
