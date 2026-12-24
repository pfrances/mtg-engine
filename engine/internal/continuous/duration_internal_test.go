package continuous

import "testing"

// TestDurationAt checks, for every point a duration has and every moment, whether the duration ends at it (#123): at the cleanup step (514.2, 611.2a), as a turn begins (611.2a), or where the turn of a player who has left the game would have begun (800.4m),
// and at no other moment of the game. [duration.at] is a pure function with a clean contract, which the whole table of its answers states at once, as no card reaches all of them.
func TestDurationAt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		duration duration
		at       Moment
		want     bool
	}{
		{"until end of turn ends at the cleanup step", duration{point: endOfTurn}, CleanupOf(0, 1), true},
		{"until end of turn ends at the cleanup step of any turn", duration{point: endOfTurn}, CleanupOf(2, 9), true},
		{"until end of turn doesn't end as a player leaves", duration{point: endOfTurn}, LeftGame(0), false},
		{"until end of turn doesn't end as a batch closes", duration{point: endOfTurn}, AsBatchCloses(), false},
		{"until end of turn doesn't end as the turn of player 0 begins, though its zero player is player 0", duration{point: endOfTurn}, TurnBegins(0), false},
		{"until end of turn doesn't end where a turn would have begun", duration{point: endOfTurn}, TurnWouldHaveBegun(0), false},
		{"until end of turn doesn't end as an effect is used up", duration{point: endOfTurn}, UsedUp(1), false},

		{"until your next turn ends as your turn begins", duration{point: nextTurnOf, player: 1}, TurnBegins(1), true},
		{"until your next turn doesn't end as another player's turn begins", duration{point: nextTurnOf, player: 1}, TurnBegins(2), false},
		{"until your next turn ends where your turn would have begun, if you have left the game", duration{point: nextTurnOf, player: 1}, TurnWouldHaveBegun(1), true},
		{"until your next turn doesn't end where another player's turn would have begun", duration{point: nextTurnOf, player: 1}, TurnWouldHaveBegun(2), false},
		{"until your next turn doesn't end at the cleanup step of your turn", duration{point: nextTurnOf, player: 1}, CleanupOf(1, 4), false},
		{"until your next turn doesn't end as you leave the game: what it gave a player, it didn't", duration{point: nextTurnOf, player: 1}, LeftGame(1), false},
		{"until your next turn doesn't end as a batch closes", duration{point: nextTurnOf, player: 1}, AsBatchCloses(), false},
		{"until your next turn doesn't end as an effect is used up", duration{point: nextTurnOf, player: 1}, UsedUp(1), false},

		{"until the end of your next turn doesn't end at the cleanup of the turn it began in, though it is yours", duration{point: endOfNextTurnOf, player: 1, turn: 2}, CleanupOf(1, 2), false},
		{"until the end of your next turn doesn't end at the cleanup of another player's turn", duration{point: endOfNextTurnOf, player: 1, turn: 2}, CleanupOf(2, 3), false},
		{"until the end of your next turn ends at the cleanup of your next turn", duration{point: endOfNextTurnOf, player: 1, turn: 2}, CleanupOf(1, 5), true},
		{"until the end of your next turn doesn't end as you leave: the control it gave ends instead (800.4a)", duration{point: endOfNextTurnOf, player: 1, turn: 2}, LeftGame(1), false},
		{"until the end of your next turn doesn't end as a batch closes", duration{point: endOfNextTurnOf, player: 1, turn: 2}, AsBatchCloses(), false},
		{"until the end of your next turn doesn't end as your turn begins", duration{point: endOfNextTurnOf, player: 1, turn: 2}, TurnBegins(1), false},
		{"until the end of your next turn doesn't end as an effect is used up", duration{point: endOfNextTurnOf, player: 1, turn: 2}, UsedUp(1), false},
		// No catalog card reaches this one: Light Up the Stage's cards leave the game with their owner, and Treasure Nabber's control ends as its player leaves (800.4a).
		{"until the end of your next turn ends where your turn would have begun, if you have left the game", duration{point: endOfNextTurnOf, player: 1, turn: 2}, TurnWouldHaveBegun(1), true},
		{"until the end of your next turn doesn't end where another player's turn would have begun", duration{point: endOfNextTurnOf, player: 1, turn: 2}, TurnWouldHaveBegun(2), false},

		{"until the end of the game doesn't end at the cleanup step", duration{point: endOfGame}, CleanupOf(0, 1), false},
		{"until the end of the game doesn't end as a player leaves", duration{point: endOfGame}, LeftGame(0), false},
		{"until the end of the game doesn't end as a batch closes", duration{point: endOfGame}, AsBatchCloses(), false},
		{"until the end of the game doesn't end as a turn begins", duration{point: endOfGame}, TurnBegins(0), false},
		{"until the end of the game doesn't end where a turn would have begun", duration{point: endOfGame}, TurnWouldHaveBegun(0), false},
		{"until the end of the game doesn't end as an effect is used up", duration{point: endOfGame}, UsedUp(1), false},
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
