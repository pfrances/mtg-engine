package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule305_1_PlayingALandPutsItOntoTheBattlefield checks 305.1, 116.2a: in a main phase of their turn, with priority and an empty stack,
// a player may play a land card from their hand, which puts it onto the battlefield.
func TestRule305_1_PlayingALandPutsItOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew

	id, err := g.PlayLand(0, inHand(t, g, 0, "Island"))
	if err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}

	if got, want := permanentNames(g, 0), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %v, want %v", got, want)
	}
	if tapped, ok := g.IsTapped(id); tapped || !ok {
		t.Errorf("IsTapped(%d) = %t, %t, want false, true", id, tapped, ok)
	}
	if got := names(g, g.Hand(0)); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty", got)
	}
}

// TestRule305_2_OneLandPerTurn checks 305.2, 505.6b: a player can normally play only one land during their turn.
func TestRule305_2_OneLandPerTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Forest")
	if _, err := g.PlayLand(0, inHand(t, g, 0, "Island")); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}

	if _, err := g.PlayLand(0, inHand(t, g, 0, "Forest")); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("second PlayLand(0, Forest) error = %v, want %v", err, engine.ErrLandAlreadyPlayed)
	}
	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
}

// TestRule305_2_LandDropComesBackEachTurn checks 305.2: the one land a player may play is per turn, so they may play another on their next turn.
func TestRule305_2_LandDropComesBackEachTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if _, err := g.PlayLand(0, inHand(t, g, 0, "Island")); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}
	for g.Turn() < 5 || g.Step() != model.StepPrecombatMain {
		passAll(t, g)
	}

	if _, err := g.PlayLand(0, inHand(t, g, 0, "Island")); err != nil {
		t.Errorf("PlayLand(0, Island) on player 0's next turn returned unexpected error: %v", err)
	}
}

// TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase checks 116.2a, 305.1, 305.3, 505.6b: a player may play a land only during a main phase of their own turn, while they have
// priority and the stack is empty. Without priority, no act of theirs is taken (117.1).
func TestRule505_6b_LandsOnlyWithPriorityInYourMainPhase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		player model.PlayerID
		setup  func(t *testing.T, g *engine.Game)
		want   error
	}{
		{name: "upkeep", player: 0, setup: func(*testing.T, *engine.Game) {}, want: engine.ErrCantPlayLandNow},
		{name: "upkeep_without_priority", player: 1, setup: func(*testing.T, *engine.Game) {}, want: engine.ErrNoPriority}, // whatever the timing
		{name: "other_players_turn", player: 1, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustPass(t, g, 0) // player 1 has priority in player 0's main phase
		}, want: engine.ErrCantPlayLandNow},
		{name: "without_priority", player: 0, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustPass(t, g, 0) // player 0 passed in their main phase
		}, want: engine.ErrNoPriority},
		{name: "with_a_spell_on_the_stack", player: 0, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
		}, want: engine.ErrCantPlayLandNow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			engine.PutInHand(g, tc.player, "Forest")
			tc.setup(t, g)

			if _, err := g.PlayLand(tc.player, inHand(t, g, tc.player, "Forest")); !errors.Is(err, tc.want) {
				t.Errorf("PlayLand(%d, Forest) error = %v, want %v", tc.player, err, tc.want)
			}
		})
	}
}

// TestRule305_1_OnlyLandCardsCanBePlayedAsLands checks 305.1: playing a land is for land cards; other cards are cast instead.
func TestRule305_1_OnlyLandCardsCanBePlayedAsLands(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Sol Ring")

	if _, err := g.PlayLand(0, inHand(t, g, 0, "Sol Ring")); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLand(0, Sol Ring) error = %v, want %v", err, engine.ErrNotALand)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %+v, want empty", got)
	}
}

// TestRule400_7_ALandPlayedIsANewObjectAndTheCardInHandIsGone checks 400.7, 305.1: player 0 plays an Island from their hand, and on their next turn asks to play the card in hand
// it was, an object that ceased to exist as it moved: the game refuses, and the Island stays the one permanent it became.
func TestRule400_7_ALandPlayedIsANewObjectAndTheCardInHandIsGone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	inHandBefore := inHand(t, g, 0, "Island")
	if _, err := g.PlayLand(0, inHandBefore); err != nil {
		t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
	}
	before := len(g.Permanents(0))
	for turn := 2; turn == 2 || g.ActivePlayer() != 0; turn++ {
		mustPassUntil(t, g, turn, model.StepPrecombatMain)
	}

	if _, err := g.PlayLand(0, inHandBefore); err == nil {
		t.Error("PlayLand(0, the Island that was in hand) on their next turn returned no error, want one: that object ceased to exist")
	}
	if got := len(g.Permanents(0)); got != before {
		t.Errorf("len(Permanents(0)) = %d, want %d", got, before)
	}
}

// TestRule712_9_TheBackFaceOfANonmodalDoubleFacedCardIsNotPlayedAsALand checks 712.9, 305.1: Sidequest: Catch a Fish's back face, Cooking Campsite, is a land,
// but only a modal double-faced card is played as one of its faces: asking to play the back face is refused, as the card isn't a land.
func TestRule712_9_TheBackFaceOfANonmodalDoubleFacedCardIsNotPlayedAsALand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Sidequest: Catch a Fish")[0]

	if _, err := g.PlayLandAs(0, id, model.FormBackFace); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLandAs(0, Sidequest: Catch a Fish, back face) = %v, want %v", err, engine.ErrNotALand)
	}
}
