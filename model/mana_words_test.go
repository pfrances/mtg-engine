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
