package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule118_7_CostReductions checks how Less reduces a cost (118.7a-d) and that Total floors it at {0} once, after increases (601.2f).
func TestRule118_7_CostReductions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  model.Cost
		want model.ManaCost
	}{
		{"generic reduces only generic (118.7a)", model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}}.Less(model.Generic(3)).Total(),
			model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}}},
		{"colored it doesn't need reduces generic (118.7b-c)", model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}}.Less(model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}}).Total(),
			model.ManaCost{}},
		{"reduction then increase, floored once (601.2f)", model.Cost{Mana: model.Generic(2)}.Less(model.Generic(3)).More(model.Generic(1)).Total(),
			model.ManaCost{}},
		{"increase then reduction, same", model.Cost{Mana: model.Generic(2)}.More(model.Generic(1)).Less(model.Generic(3)).Total(),
			model.ManaCost{}},
	}
	for _, tt := range tests {
		if tt.got.Mana != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, tt.got.Mana, tt.want)
		}
	}
}
