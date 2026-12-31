package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule118_7_CostReductions checks how Less reduces a cost (118.7a-d), which may leave generic mana below 0 for the engine to floor once all the changes are applied (601.2f).
func TestRule118_7_CostReductions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  model.Cost
		want model.ManaCost
	}{
		{"generic reduces only generic (118.7a)", model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 3}}.Less(model.Generic(3)),
			model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}}},
		{"colored it doesn't need reduces generic (118.7b-c)", model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}}.Less(model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}}),
			model.ManaCost{}},
		{"reduction then increase (601.2f)", model.Cost{Mana: model.Generic(2)}.Less(model.Generic(3)).More(model.Generic(1)),
			model.ManaCost{}},
		{"increase then reduction, same", model.Cost{Mana: model.Generic(2)}.More(model.Generic(1)).Less(model.Generic(3)),
			model.ManaCost{}},
		{"generic mana goes below 0, which the engine floors", model.Cost{Mana: model.Generic(1)}.Less(model.Generic(3)),
			model.ManaCost{Generic: -2}},
	}
	for _, tt := range tests {
		if tt.got.Mana != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, tt.got.Mana, tt.want)
		}
	}
}

// TestRule202_3_PhyrexianManaSymbolCountsAsOneInTheManaValue checks 202.3, 107.4f: each Phyrexian mana symbol adds 1 to the mana value, as a colored symbol does.
func TestRule202_3_PhyrexianManaSymbolCountsAsOneInTheManaValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cost model.ManaCost
		want int
	}{
		{name: "one_symbol", cost: model.ManaCost{Phyrexian: model.Mana{model.ColorWhite: 1}}, want: 1},
		{name: "with_generic_mana_Tezzerets_Gambit", cost: model.ManaCost{Phyrexian: model.Mana{model.ColorBlue: 1}, Generic: 3}, want: 4},
		{name: "two_symbols_and_a_colored_one", cost: model.ManaCost{Phyrexian: model.Mana{model.ColorBlack: 2}, Symbols: model.Mana{model.ColorGreen: 1}}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.cost.ManaValue(); got != tc.want {
				t.Errorf("ManaValue() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule105_2_PhyrexianManaSymbolGivesItsColor checks 202.2, 105.2, 107.4f: the colors of a mana cost are those of its mana symbols, Phyrexian ones included.
func TestRule105_2_PhyrexianManaSymbolGivesItsColor(t *testing.T) {
	t.Parallel()

	cost := model.ManaCost{Phyrexian: model.Mana{model.ColorBlue: 1}, Symbols: model.Mana{model.ColorGreen: 1}, Generic: 3}
	if got, want := cost.Colors(), model.NewColors(model.ColorBlue, model.ColorGreen); got != want {
		t.Errorf("Colors() = %v, want %v", got, want)
	}
}

// TestRule601_2f_PlusAddsPhyrexianManaSymbols checks 601.2f, 107.4f: adding a cost with a Phyrexian mana symbol to another keeps the symbols of both, by color.
func TestRule601_2f_PlusAddsPhyrexianManaSymbols(t *testing.T) {
	t.Parallel()

	cost := model.ManaCost{Phyrexian: model.Mana{model.ColorBlack: 1}, Generic: 1}.Plus(model.ManaCost{Phyrexian: model.Mana{model.ColorBlack: 1, model.ColorWhite: 1}})
	want := model.ManaCost{Phyrexian: model.Mana{model.ColorBlack: 2, model.ColorWhite: 1}, Generic: 1}
	if cost != want {
		t.Errorf("Plus() = %+v, want %+v", cost, want)
	}
}

// TestRule118_7_ASpellCostsLessIfItsConditionHolds checks 118.7, 601.2f: "This spell costs {n} less to cast if [condition]" reduces the generic mana of the cost
// by n while the condition holds, and leaves the cost as it is otherwise.
func TestRule118_7_ASpellCostsLessIfItsConditionHolds(t *testing.T) {
	t.Parallel()

	cost := model.Cost{Mana: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorBlue: 1}}}
	reduced := model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}}}
	twoLess := model.Cost{Mana: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}}}
	tests := []struct {
		name string
		n    int
		from model.Zone
		want model.Cost
	}{
		{name: "condition_holds", n: 3, from: model.ZoneHand, want: reduced},
		{name: "another_amount", n: 2, from: model.ZoneHand, want: twoLess},
		{name: "condition_fails", n: 3, from: model.ZoneGraveyard, want: cost},
	}
	fromHand := func(_ model.View, c model.AnnouncedCasting) bool { return c.From == model.ZoneHand }
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.CostsLessIf(tc.n, fromHand)(watching{}, model.AnnouncedCasting{From: tc.from}, cost); got != tc.want {
				t.Errorf("CostsLessIf(%d)() = %+v, want %+v", tc.n, got, tc.want)
			}
		})
	}
}

// TestRule601_2f_CostLessAndCostMoreChangeTheGenericMana checks 601.2f, 118.7a: "spells cost {n} less to cast" takes n generic mana from what the spells cost,
// "{n} more" adds it, for the spells the filter says.
func TestRule601_2f_CostLessAndCostMoreChangeTheGenericMana(t *testing.T) {
	t.Parallel()

	fromHand := func(_ model.View, c model.AnnouncedCasting) bool { return c.From == model.ZoneHand }
	tests := []struct {
		name string
		got  model.SpellCostEffect
		want model.CostChange
	}{
		{name: "less", got: model.CostLess(2, fromHand), want: model.CostChange{Generic: -2}},
		{name: "more", got: model.CostMore(1, fromHand), want: model.CostChange{Generic: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.got.CostChange != tc.want {
				t.Errorf("CostChange = %+v, want %+v", tc.got.CostChange, tc.want)
			}
			if !tc.got.Spells(watching{}, model.AnnouncedCasting{From: model.ZoneHand}) {
				t.Error("Spells(cast from the hand) = false, want true")
			}
			if tc.got.Spells(watching{}, model.AnnouncedCasting{From: model.ZoneGraveyard}) {
				t.Error("Spells(cast from the graveyard) = true, want false")
			}
		})
	}
}
