package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule103_4_TheStartingLifeTotalDependsOnTheFormat checks 103.4, 103.4c, 103.4d, 903.12f.
func TestRule103_4_TheStartingLifeTotalDependsOnTheFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		format  model.Format
		players int
		want    int
	}{
		{name: "no_commander", format: model.FormatNoCommander, players: 2, want: 20},
		{name: "commander", format: model.FormatCommander, players: 4, want: 40},
		{name: "two_player_brawl", format: model.FormatBrawl, players: 2, want: 25},
		{name: "multiplayer_brawl", format: model.FormatBrawl, players: 3, want: 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.format.StartingLife(tc.players); got != tc.want {
				t.Errorf("StartingLife(%d) = %d, want %d", tc.players, got, tc.want)
			}
		})
	}
}
