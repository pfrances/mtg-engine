package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule903_6_CommanderStartsInTheCommandZone checks 903.6, 408.3: each player's commander starts the game in the command zone, not in their library or hand.
func TestRule903_6_CommanderStartsInTheCommandZone(t *testing.T) {
	t.Parallel()

	commanders := []string{"Atraxa, Praetors' Voice", "Tobias Andrion"}
	g, err := engine.NewCommanderGame(commanders)
	if err != nil {
		t.Fatalf("NewCommanderGame(%q) returned unexpected error: %v", commanders, err)
	}

	if got := g.PlayerCount(); got != 2 {
		t.Errorf("PlayerCount() = %d, want 2", got)
	}
	for p, name := range commanders {
		if got, want := g.CommandZone(p), []string{name}; !slices.Equal(got, want) {
			t.Errorf("CommandZone(%d) = %q, want %q", p, got, want)
		}
		if got := g.Hand(p); len(got) != 0 {
			t.Errorf("Hand(%d) = %q, want empty", p, got)
		}
	}
}

// TestRule903_3_CommanderIsACreatureCard checks 903.3, 109.3: a commander must be a creature card, so the game doesn't start with any other card as a commander,
// nor with a card whose characteristics the engine doesn't know.
func TestRule903_3_CommanderIsACreatureCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		wantErr    error
	}{
		{name: "noncreature", commanders: []string{"Atraxa, Praetors' Voice", "Sol Ring"}, wantErr: engine.ErrCantBeCommander},
		{name: "unknown_card", commanders: []string{"Atraxa, Praetors' Voice", "Black Lotus"}, wantErr: engine.ErrUnknownCard},
		{name: "one_player", commanders: []string{"Atraxa, Praetors' Voice"}, wantErr: engine.ErrTooFewPlayers},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := engine.NewCommanderGame(tc.commanders); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewCommanderGame(%q) error = %v, want %v", tc.commanders, err, tc.wantErr)
			}
		})
	}
}
