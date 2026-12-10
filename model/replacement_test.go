package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestPreventTheNextOfNothingIsNoEffect checks 615.7: a shield of no damage, or around no recipient, prevents nothing, so PreventTheNext makes no replacement effect,
// rather than one with no amount, which would prevent all damage, or with no recipient, which would watch every object and player.
func TestPreventTheNextOfNothingIsNoEffect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		to   model.Recipient
	}{
		{"no damage", 0, model.RecipientPlayer(1)},
		{"less than no damage", -2, model.RecipientPlayer(1)},
		{"no recipient", 3, model.Recipient{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := model.PreventTheNext("Prevent the next damage.", tt.n, tt.to); len(got.Replacements) != 0 {
				t.Errorf("PreventTheNext(%d, %+v) has %d replacement effects, want none", tt.n, tt.to, len(got.Replacements))
			}
		})
	}
}
