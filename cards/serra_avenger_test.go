package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func avengerAt(t *testing.T, turn int, active model.PlayerID, players int, battlefield ...string) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: turn, Active: active, Step: model.StepPrecombatMain, Players: make([]engine.PlayerStart, players)}
	for i := range s.Players {
		s.Players[i] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")}
	}
	s.Players[0].Hand = []string{"Serra Avenger"}
	s.Battlefield = permanentsNamed(append([]string{"Plains", "Plains"}, battlefield...)...)
	return mustGameAt(t, s)
}

// TestSerraAvengerCantBeCastInItsControllersFirstThreeTurns checks "You can't cast Serra Avenger during your first, second, or third turns of the game.":
// its player's own turns are counted, not the game's.
func TestSerraAvengerCantBeCastInItsControllersFirstThreeTurns(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		turn    int
		players int
		want    bool
	}{
		{name: "third turn of two players", turn: 5, players: 2},
		{name: "fourth turn of two players", turn: 7, players: 2, want: true},
		{name: "third turn of three players", turn: 7, players: 3},
		{name: "fourth turn of three players", turn: 10, players: 3, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := avengerAt(t, tc.turn, 0, tc.players)

			err := g.CastSpell(0, mustInHand(t, g, "Serra Avenger"), engine.CastChoices{})

			if got := err == nil; got != tc.want {
				t.Errorf("CastSpell(0, Serra Avenger) on turn %d = %v, want castable %t", tc.turn, err, tc.want)
			}
		})
	}
}

// TestSerraAvengerCountsTheTurnsAsTheGameGoesOn has player 0 wait from their third turn to their fourth, from a turn of theirs or of their opponent.
func TestSerraAvengerCountsTheTurnsAsTheGameGoesOn(t *testing.T) {
	t.Parallel()

	for name, start := range map[string]struct {
		turn   int
		active model.PlayerID
	}{
		"from their own turn":        {turn: 5},
		"from their opponent's turn": {turn: 6, active: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := avengerAt(t, start.turn, start.active, 2)

			mustPassTo(t, g, 7, model.StepPrecombatMain)

			mustCastAndResolve(t, g, "Serra Avenger")
		})
	}
}

// TestSerraAvengerMayBeCastDuringAnOpponentsTurn checks "your first, second, or third turns": with Vedalken Orrery, during player 1's turn, before player 0's fourth.
func TestSerraAvengerMayBeCastDuringAnOpponentsTurn(t *testing.T) {
	t.Parallel()

	g := avengerAt(t, 4, 1, 2, "Vedalken Orrery")
	mustPass(t, g, 1)

	mustCastAndResolve(t, g, "Serra Avenger")
}
