package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule107_3a_OnlyACostWithXTakesAValueForIt checks 107.3a and 107.1b: X is announced for a cost that has it, in its mana or its life (107.3a), and a negative
// number can't be chosen (107.1b).
func TestRule107_3a_OnlyACostWithXTakesAValueForIt(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		cost  model.Cost
		x     int
		legal bool
		life  int
	}{
		{name: "x_mana", cost: model.Cost{Mana: model.ManaCost{X: 1}}, x: 3, legal: true},
		{name: "x_life_twice_besides_life", cost: model.Cost{Life: 2, XLife: 2}, x: 3, legal: true, life: 8},
		{name: "no_x", cost: model.Cost{Life: 2}, x: 1, life: 2},
		{name: "no_x_and_zero", cost: model.Cost{Life: 2}, x: 0, legal: true, life: 2},
		{name: "below_zero", cost: model.Cost{Mana: model.ManaCost{X: 1}}, x: -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.cost.LegalX(tt.x); got != tt.legal {
				t.Errorf("LegalX(%d) = %t, want %t", tt.x, got, tt.legal)
			}
			if got := tt.cost.LifeFor(max(tt.x, 0)); got != tt.life {
				t.Errorf("LifeFor(%d) = %d, want %d", max(tt.x, 0), got, tt.life)
			}
		})
	}
}

// TestRule702_125a_ACostChangeForEachOpponentIsMadeOncePerOpponent checks 702.125a: "{1} less for each opponent" reduces once for each opponent.
func TestRule702_125a_ACostChangeForEachOpponentIsMadeOncePerOpponent(t *testing.T) {
	t.Parallel()

	undaunted := model.SpellCostEffect{Generic: -1, ForEach: model.Opponents}
	view := board{players: []model.PlayerID{0, 1, 3}}
	if got, want := undaunted.Change(view), (model.CostChange{Generic: -2}); got != want {
		t.Errorf("Change() = %+v, want %+v", got, want)
	}
}
