package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule604_3a_PowerAndToughnessEqualToDefinesItsOwnObject checks 604.3a, 613.4a: "[This object]'s power and toughness are each equal to [a number]" is a
// characteristic-defining ability that sets both of its own object alone to the number, as it is then.
func TestRule604_3a_PowerAndToughnessEqualToDefinesItsOwnObject(t *testing.T) {
	t.Parallel()

	n := 2
	got := model.PowerAndToughnessEqualTo(func(model.View) int { return n })

	if !got.CharacteristicDefining || got.Zones != 0 {
		t.Errorf("CharacteristicDefining, Zones = %t, %b, want true and no zones", got.CharacteristicDefining, got.Zones)
	}
	scope, ok := got.Effect.Objects.(model.Matching)
	if !ok || !scope.Filter.Matches(watching{}, model.Object{ID: 1, Kind: model.ObjectKindCard}) || scope.Filter.Matches(watching{}, model.Object{ID: 2, Kind: model.ObjectKindCard}) {
		t.Errorf("scope = %+v, want the object itself alone", got.Effect.Objects)
	}
	if len(got.Effect.Mods) != 1 {
		t.Fatalf("len(Mods) = %d, want 1", len(got.Effect.Mods))
	}
	set, ok := got.Effect.Mods[0].(model.SetPT)
	if !ok {
		t.Fatalf("Mods[0] is a %T, want SetPT", got.Effect.Mods[0])
	}
	for _, want := range []int{2, 5} {
		n = want
		if pt := set.PT.At(watching{}, model.Object{}); pt != (model.PT{Power: want, Toughness: want}) {
			t.Errorf("At() = %+v, want %d/%d", pt, want, want)
		}
	}
}
