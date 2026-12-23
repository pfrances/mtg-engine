package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule107_1b_WardAsksForNoLifeForANegativeNumber checks 107.1b, 119.4b: a ward that asks for a negative amount of life, fixed or worked out as it resolves, asks for 0.
func TestRule107_1b_WardAsksForNoLifeForANegativeNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ward model.TriggeredAbility
	}{
		{name: "fixed", ward: model.WardPayLife(-3)},
		{name: "worked_out", ward: model.WardPayLife(func(model.View) int { return -3 })},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := &recordingCtx{pays: true, objects: map[model.ObjectID]model.Object{
				1: {ID: 1, Kind: model.ObjectKindPermanent},
				2: {ID: 2, Kind: model.ObjectKindSpell, Controller: 1},
			}}
			triggered := tt.ward.Triggers(ctx, model.Batch{Events: []model.Event{model.BecameTarget{Object: 1, Of: 2}}})
			if len(triggered) != 1 {
				t.Fatalf("len(Triggers()) = %d, want 1", len(triggered))
			}
			triggered[0].Effect().Resolve(ctx, []int{0}, nil, nil)
			if want := []string{"player 1 may pay 0 life"}; !slices.Equal(ctx.actions, want) {
				t.Errorf("ward did %q, want %q", ctx.actions, want)
			}
		})
	}
}

// TestRule702_21a_WardCountersUnlessTheOpponentPays checks 702.21a: "Ward [cost]" triggers as its permanent becomes the target of a spell or ability
// an opponent controls, and counters it unless that player pays the cost.
func TestRule702_21a_WardCountersUnlessTheOpponentPays(t *testing.T) {
	t.Parallel()

	objects := map[model.ObjectID]model.Object{
		1: {ID: 1, Kind: model.ObjectKindPermanent},
		2: {ID: 2, Kind: model.ObjectKindSpell, Controller: 1},
		3: {ID: 3, Kind: model.ObjectKindAbility, Controller: 1},
		4: {ID: 4, Kind: model.ObjectKindSpell, Controller: 0},
		5: {ID: 5, Kind: model.ObjectKindPermanent},
	}
	ward := model.Ward(model.Generic(1)) // Coppercoat Vanguard
	if got := ward.Keyword(); got != model.KeywordWard {
		t.Errorf("Keyword() = %v, want ward", got)
	}
	tests := []struct {
		name       string
		target, of model.ObjectID
		pays       bool
		want       []string
	}{
		{name: "an_opponents_spell", target: 1, of: 2, want: []string{"player 1 may pay 1 generic", "counter [2]"}},
		{name: "an_opponents_ability", target: 1, of: 3, want: []string{"player 1 may pay 1 generic", "counter [3]"}},
		{name: "paid", target: 1, of: 2, pays: true, want: []string{"player 1 may pay 1 generic"}},
		{name: "your_spell", target: 1, of: 4},
		{name: "another_permanent_targeted", target: 5, of: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := &recordingCtx{objects: objects, pays: tc.pays}
			for _, triggering := range ward.Triggers(ctx, model.Batch{Events: []model.Event{model.BecameTarget{Object: tc.target, Of: tc.of}}}) {
				triggering.Effect().Resolve(ctx, []int{0}, [][]model.Target{}, nil)
			}
			if !slices.Equal(ctx.actions, tc.want) {
				t.Errorf("ward did %q, want %q", ctx.actions, tc.want)
			}
		})
	}
}
