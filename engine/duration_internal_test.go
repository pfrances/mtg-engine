package engine

import "testing"

// TestDurationAt checks, for every point a duration has and every moment, whether the duration ends at it (#123): at the cleanup step (514.2, 611.2a), or as a turn begins (611.2a),
// and at no other moment of the game. [duration.at] is a pure function with a clean contract, which the whole table of its answers states at once, as no card reaches all of them.
func TestDurationAt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		duration duration
		at       moment
		want     bool
	}{
		{"until end of turn ends at the cleanup step", duration{point: endOfTurn}, cleanupOf(0, 1), true},
		{"until end of turn ends at the cleanup step of any turn", duration{point: endOfTurn}, cleanupOf(2, 9), true},
		{"until end of turn doesn't end as a player leaves", duration{point: endOfTurn}, leftGame(0), false},
		{"until end of turn doesn't end as a batch closes", duration{point: endOfTurn}, batchCloses(), false},
		{"until end of turn doesn't end as the turn of player 0 begins, though its zero player is player 0", duration{point: endOfTurn}, turnBegins(0), false},

		{"until your next turn ends as your turn begins", duration{point: nextTurnOf, player: 1}, turnBegins(1), true},
		{"until your next turn doesn't end as another player's turn begins", duration{point: nextTurnOf, player: 1}, turnBegins(2), false},
		{"until your next turn doesn't end at the cleanup step of your turn", duration{point: nextTurnOf, player: 1}, cleanupOf(1, 4), false},
		{"until your next turn doesn't end as you leave the game: what it gave a player, it didn't", duration{point: nextTurnOf, player: 1}, leftGame(1), false},
		{"until your next turn doesn't end as a batch closes", duration{point: nextTurnOf, player: 1}, batchCloses(), false},

		{"until the end of your next turn doesn't end at the cleanup of the turn it began in, though it is yours", duration{point: endOfNextTurnOf, player: 1, turn: 2}, cleanupOf(1, 2), false},
		{"until the end of your next turn doesn't end at the cleanup of another player's turn", duration{point: endOfNextTurnOf, player: 1, turn: 2}, cleanupOf(2, 3), false},
		{"until the end of your next turn ends at the cleanup of your next turn", duration{point: endOfNextTurnOf, player: 1, turn: 2}, cleanupOf(1, 5), true},
		{"until the end of your next turn doesn't end as you leave: the control it gave ends instead (800.4a)", duration{point: endOfNextTurnOf, player: 1, turn: 2}, leftGame(1), false},
		{"until the end of your next turn doesn't end as a batch closes", duration{point: endOfNextTurnOf, player: 1, turn: 2}, batchCloses(), false},
		{"until the end of your next turn doesn't end as your turn begins", duration{point: endOfNextTurnOf, player: 1, turn: 2}, turnBegins(1), false},

		{"until the end of the game doesn't end at the cleanup step", duration{point: endOfGame}, cleanupOf(0, 1), false},
		{"until the end of the game doesn't end as a player leaves", duration{point: endOfGame}, leftGame(0), false},
		{"until the end of the game doesn't end as a batch closes", duration{point: endOfGame}, batchCloses(), false},
		{"until the end of the game doesn't end as a turn begins", duration{point: endOfGame}, turnBegins(0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.duration.at(tt.at); got != tt.want {
				t.Errorf("%+v.at(%+v) = %t, want %t", tt.duration, tt.at, got, tt.want)
			}
		})
	}
}
