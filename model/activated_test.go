package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule606_4_ALoyaltyAbilityCostsItsLoyaltySymbol checks 606.2, 606.4: "[+N]" costs putting N loyalty counters on the permanent, "[−N]" removing N from it,
// and "0" neither, and each is a loyalty ability that is no keyword.
func TestRule606_4_ALoyaltyAbilityCostsItsLoyaltySymbol(t *testing.T) {
	t.Parallel()

	loyalty := func(n int) model.CounterCost { return model.CounterCost{Kind: model.CounterKindLoyalty, N: n} }
	tests := []struct {
		name   string
		change int
		want   model.Cost
	}{
		{name: "plus_one", change: 1, want: model.Cost{PutCounters: loyalty(1)}}, // Liliana, the Last Hope
		{name: "zero", change: 0},
		{name: "minus_seven", change: -7, want: model.Cost{RemoveCounters: loyalty(7)}}, // Liliana, Death's Majesty
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := model.LoyaltyAbility(tc.change, model.Do(nothing))
			if want := (shape{cost: tc.want, loyalty: true}); shapeOf(got) != want {
				t.Errorf("LoyaltyAbility(%d) = %+v, want %+v", tc.change, shapeOf(got), want)
			}
		})
	}
}

// TestRule702_29a_CyclingDiscardsItsCardToDrawACard checks 702.29a: "Cycling [cost]" is "[Cost], Discard this card: Draw a card.", a cycling ability
// that can be activated any time its controller has priority.
func TestRule702_29a_CyclingDiscardsItsCardToDrawACard(t *testing.T) {
	t.Parallel()

	mana := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}} // Dissenter's Deliverance
	got := model.Cycling(model.Cost{Mana: mana})

	if want := (shape{cost: model.Cost{Mana: mana, DiscardSelf: true, Cycling: true}, keyword: model.KeywordCycling}); shapeOf(got) != want {
		t.Errorf("Cycling() = %+v, want %+v", shapeOf(got), want)
	}
	ctx := &recordingCtx{}
	got.Effect.Resolve(ctx, []int{0}, [][]model.Target{}, nil)
	if want := []string{"draw 1 by [0]"}; !slices.Equal(ctx.actions, want) {
		t.Errorf("Resolve() did %q, want %q", ctx.actions, want)
	}
}
