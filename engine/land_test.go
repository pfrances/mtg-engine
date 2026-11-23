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

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew

	id, err := g.PlayLand(0, "Island")
	if err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}

	if got, want := permanentNames(g, 0), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %v, want %v", got, want)
	}
	if tapped, ok := g.IsTapped(id); tapped || !ok {
		t.Errorf("IsTapped(%d) = %t, %t, want false, true", id, tapped, ok)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty", got)
	}
}

// TestRule305_2_OneLandPerTurn checks 305.2, 505.6b: a player can play only one land during their turn.
func TestRule305_2_OneLandPerTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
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

	g := mustNewGameInMainPhase(t)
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

// TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase checks 305.1, 305.3, 505.6b: a player may play a land only during a main phase of their own turn, while they have priority and the stack is empty.
func TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		player engine.PlayerID
		setup  func(t *testing.T, g *engine.Game)
	}{
		{name: "upkeep", player: 0, setup: func(*testing.T, *engine.Game) {}},
		{name: "other_players_turn", player: 1, setup: func(_ *testing.T, g *engine.Game) {
			passAll(g)
			passAll(g)
			g.PassPriority() // player 1 has priority in player 0's main phase
		}},
		{name: "without_priority", player: 0, setup: func(_ *testing.T, g *engine.Game) {
			passAll(g)
			passAll(g)
			g.PassPriority() // player 0 passed in their main phase
		}},
		{name: "with_a_spell_on_the_stack", player: 0, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(g)
			passAll(g)
			mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			engine.PutInHand(g, tc.player, "Forest")
			tc.setup(t, g)

			if _, err := g.PlayLand(tc.player, "Forest"); !errors.Is(err, engine.ErrCantPlayLandNow) {
				t.Errorf("PlayLand(%d, Forest) error = %v, want %v", tc.player, err, engine.ErrCantPlayLandNow)
			}
		})
	}
}

// TestRule305_1_OnlyLandCardsCanBePlayedAsLands checks 305.1: playing a land is for land cards; other cards are cast instead.
func TestRule305_1_OnlyLandCardsCanBePlayedAsLands(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Sol Ring")

	if _, err := g.PlayLand(0, "Sol Ring"); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLand(0, Sol Ring) error = %v, want %v", err, engine.ErrNotALand)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %+v, want empty", got)
	}
}

// TestRule305_1_CardsOutsideTheCatalogCantBePlayed checks 109.3, 305.1: the engine doesn't know whether a card outside its catalog is a land, so it refuses to play it.
func TestRule305_1_CardsOutsideTheCatalogCantBePlayed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Dryad Arbor")

	if _, err := g.PlayLand(0, "Dryad Arbor"); !errors.Is(err, engine.ErrUnknownCard) {
		t.Errorf("PlayLand(0, Dryad Arbor) error = %v, want %v", err, engine.ErrUnknownCard)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %+v, want empty", got)
	}
}
