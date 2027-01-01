package model_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/model"
)

// TestRule113_6e_ThisSpellHasFunctionsOnTheStack checks 113.6e: an ability of a card that grants it keywords that modify how it can be cast functions only
// on the stack, and applies to that card alone, while its condition holds.
func TestRule113_6e_ThisSpellHasFunctionsOnTheStack(t *testing.T) {
	t.Parallel()

	flash := model.NewKeywordSet(model.KeywordFlash)
	tests := []struct {
		name  string
		holds bool
	}{
		{name: "condition_holds", holds: true},
		{name: "condition_fails"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := model.ThisSpellHas(flash, func(model.View) bool { return tc.holds })

			if got.Zones != model.NewZoneSet(model.ZoneStack) {
				t.Errorf("Zones = %b, want the stack alone", got.Zones)
			}
			if diff := cmp.Diff([]model.Mod{model.AddKeywords{Keywords: flash}}, got.Effect.Mods); diff != "" {
				t.Errorf("Mods mismatch (-want +got):\n%s", diff)
			}
			scope, ok := got.Effect.Objects.(model.Matching)
			if !ok {
				t.Fatalf("scope is a %T, want a Matching", got.Effect.Objects)
			}
			if holds := got.Condition(watching{}); holds != tc.holds {
				t.Errorf("Condition() = %t, want %t", holds, tc.holds)
			}
			if !scope.Filter.Matches(watching{}, model.Object{ID: 1, Kind: model.ObjectKindSpell}) {
				t.Error("Matches(this spell) = false, want true")
			}
			if scope.Filter.Matches(watching{}, model.Object{ID: 2, Kind: model.ObjectKindSpell}) {
				t.Error("Matches(another spell) = true, want false")
			}
		})
	}
}
