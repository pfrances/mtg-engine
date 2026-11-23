package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule305_1_PlayingALandPutsItOntoTheBattlefield checks 305.1, 116.2a: in a main phase of their turn, with priority and an empty stack,
// a player may play a land card from their hand, which puts it onto the battlefield.
func TestRule305_1_PlayingALandPutsItOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t) // player 0 holds the Island they drew

	if _, err := g.PlayLand(0, "Island"); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}

	if got, want := g.Battlefield(0), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Battlefield(0) = %v, want %v", got, want)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty", got)
	}
}

// TestRule305_2_OneLandPerTurn checks 305.2, 505.6b: a player can play only one land during their turn.
func TestRule305_2_OneLandPerTurn(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	engine.PutInHand(g, 0, "Forest")
	if _, err := g.PlayLand(0, "Island"); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}

	if _, err := g.PlayLand(0, "Forest"); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("second PlayLand(0, Forest) error = %v, want %v", err, engine.ErrLandAlreadyPlayed)
	}
	if got, want := g.Hand(0), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
}

// TestRule305_2_LandDropComesBackEachTurn checks 305.2: the one land a player may play is per turn, so they may play another on their next turn.
func TestRule305_2_LandDropComesBackEachTurn(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	if _, err := g.PlayLand(0, "Island"); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}
	for g.Turn() < 5 || g.Step() != engine.StepPrecombatMain {
		passAll(g)
	}

	if _, err := g.PlayLand(0, "Island"); err != nil {
		t.Errorf("PlayLand(0, Island) on player 0's next turn returned unexpected error: %v", err)
	}
}

// TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase checks 305.1, 305.3, 505.6b: a player may play a land only during a main phase of their own turn, while they have priority.
func TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		player int
		setup  func(g *engine.Game)
	}{
		{name: "during the upkeep", player: 0, setup: func(*engine.Game) {}},
		{name: "on another player's turn", player: 1, setup: func(g *engine.Game) {
			passAll(g)
			passAll(g)
			g.PassPriority() // player 1 has priority in player 0's main phase
		}},
		{name: "without priority", player: 0, setup: func(g *engine.Game) {
			passAll(g)
			passAll(g)
			g.PassPriority() // player 0 passed in their main phase
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			engine.PutInHand(g, tt.player, "Forest")
			tt.setup(g)

			if _, err := g.PlayLand(tt.player, "Forest"); !errors.Is(err, engine.ErrCantPlayLandNow) {
				t.Errorf("PlayLand(%d, Forest) %s error = %v, want %v", tt.player, tt.name, err, engine.ErrCantPlayLandNow)
			}
		})
	}
}

// TestRule305_1_OnlyLandCardsCanBePlayedAsLands checks 305.1: playing a land is for land cards; other cards are cast instead.
func TestRule305_1_OnlyLandCardsCanBePlayedAsLands(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	engine.PutInHand(g, 0, "Sol Ring")

	if _, err := g.PlayLand(0, "Sol Ring"); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLand(0, Sol Ring) error = %v, want %v", err, engine.ErrNotALand)
	}
	if got := g.Battlefield(0); len(got) != 0 {
		t.Errorf("Battlefield(0) = %v, want empty", got)
	}
}
