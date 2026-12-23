package model_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

// divide is an effect that divides the amount among up to two target creatures and records its shares.
func divide[N model.Number](amount N, got *[]string) model.Effect {
	return model.OnDivided(amount, model.UpTo(2, model.TargetPermanent(model.ObjectFilter{})),
		func(_ model.Ctx, shares []model.Share[model.ObjectID]) { *got = append(*got, fmt.Sprint(shares)) })
}

// TestRule601_2d_EachModeAndHalfIsGivenItsOwnShares checks 601.2d, 700.2d, 702.102d: the instructions of each mode, or half, are given the shares of its own targets.
func TestRule601_2d_EachModeAndHalfIsGivenItsOwnShares(t *testing.T) {
	t.Parallel()

	targets := [][]model.Target{{model.TargetObject(2)}, {model.TargetObject(3)}}
	division := [][]int{{4}, {5}}
	want := []string{"[{2 4}]", "[{3 5}]"}

	var modes, halves []string
	model.Choose(2, 2, model.NewMode("a", divide(4, &modes)), model.NewMode("b", divide(5, &modes))).Resolve(&recordingCtx{}, []int{0, 1}, targets, division)
	model.Fuse(divide(4, &halves), divide(5, &halves)).Resolve(&recordingCtx{}, []int{0}, targets, division)

	if !slices.Equal(modes, want) || !slices.Equal(halves, want) {
		t.Errorf("shares of the modes = %q, of the halves = %q, want %q", modes, halves, want)
	}
}

// TestRule107_1b_ANegativeAmountDividedIsZero checks 107.1b, 601.2d.
func TestRule107_1b_ANegativeAmountDividedIsZero(t *testing.T) {
	t.Parallel()

	var got []string
	instance := divide(func(model.View) int { return -3 }, &got).Announcement().Modes[0].Targets[0]

	if amount, divided := instance.Divided(nil); amount != 0 || !divided {
		t.Errorf("Divided() = %d, %t, want 0, true", amount, divided)
	}
}

// TestRule601_2d_CheckRejectsMoreTargetsThanTheAmountDividedMayBe checks 601.2d: each of the targets that must be chosen must be able to receive 1.
func TestRule601_2d_CheckRejectsMoreTargetsThanTheAmountDividedMayBe(t *testing.T) {
	t.Parallel()

	creatures := model.TargetPermanent(model.ObjectFilter{})
	variable := func(model.View) int { return 3 }
	nothing := func(model.Ctx, []model.Share[model.ObjectID]) {}
	for name, tc := range map[string]struct {
		effect  model.Effect
		wantErr bool
	}{
		"one target of 1":          {effect: model.OnDivided(1, creatures, nothing)},
		"two targets of 1":         {effect: model.OnDivided(1, model.Exactly(2, creatures), nothing), wantErr: true},
		"one target of a variable": {effect: model.OnDivided(variable, creatures, nothing), wantErr: true},
		"any number of a variable": {effect: model.OnDivided(variable, model.UpTo(2, creatures), nothing)},
		"a variable number of 3":   {effect: model.OnDivided(3, model.Exactly(variable, creatures), nothing), wantErr: true},
		"without instructions":     {effect: model.OnDivided[model.ObjectID](1, creatures, nil), wantErr: true},
	} {
		err := instant(model.CopiableValues{Name: "Test Spell"}, tc.effect).Check()
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: Check() = %v, want an error: %t", name, err, tc.wantErr)
		}
	}
}
