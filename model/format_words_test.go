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

// TestOnlyTheDeclaredFormatsAreKnown checks what a game refuses a format by (issue 181): the zero value, as one past the constants, is none of them.
func TestOnlyTheDeclaredFormatsAreKnown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format model.Format
		want   bool
	}{
		{format: 0},
		{format: model.FormatNoCommander, want: true},
		{format: model.FormatCommander, want: true},
		{format: model.FormatBrawl, want: true},
		{format: model.FormatBrawl + 1},
	}
	for _, tc := range tests {
		if got := tc.format.Known(); got != tc.want {
			t.Errorf("Format(%d).Known() = %t, want %t", tc.format, got, tc.want)
		}
	}
}
