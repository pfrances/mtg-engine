package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule903_7_CommanderPlayersStartAt40Life checks 903.7: each player in a Commander game sets their life total to 40.
func TestRule903_7_CommanderPlayersStartAt40Life(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)

	for p := range model.PlayerID(g.PlayerCount()) {
		if got := g.Life(p); got != 40 {
			t.Errorf("Life(%d) = %d, want 40", p, got)
		}
	}
}

// TestRule704_5a_ZeroOrLessLifeLoses checks 704.5a: a player with 0 or less life loses the game the next time state-based actions are checked.
func TestRule704_5a_ZeroOrLessLifeLoses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		life int
	}{
		{name: "zero", life: 0},
		{name: "negative", life: -3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			engine.SetLife(g, 1, tc.life)

			passAll(t, g) // the draw step begins, and state-based actions are checked before player 0 receives priority

			if !g.HasLost(1) {
				t.Errorf("HasLost(1) at %d life = false, want true", tc.life)
			}
			if g.HasLost(0) {
				t.Errorf("HasLost(0) at %d life = true, want false", g.Life(0))
			}
		})
	}
}

// TestRule704_3_StateBasedActionsBeforeEachPriority checks 704.3, 117.5: state-based actions are checked every time a player would receive priority, not only as a step begins.
// Player 0 drops to 0 life while holding priority, so loses as they pass it.
func TestRule704_3_StateBasedActionsBeforeEachPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.SetLife(g, 0, 0)

	mustPass(t, g, 0) // player 1 would receive priority

	if !g.HasLost(0) {
		t.Errorf("HasLost(0) after passing at 0 life = false, want true")
	}
	mustPass(t, g, 1) // player 1
	mustPass(t, g, 2) // player 2
	if got := g.Step(); got != model.StepPrecombatMain {
		t.Errorf("Step() before player 3 passed = %v, want %v", got, model.StepPrecombatMain)
	}
}

// TestRule117_3c_StateBasedActionsBeforeTheActorGetsPriorityBack checks 117.3c, 704.3: a player who casts a spell, plays a land or activates a mana ability receives priority again,
// so state-based actions are checked first. A player at 0 life loses right after acting, and priority goes to the next player in turn order (800.4a).
func TestRule117_3c_StateBasedActionsBeforeTheActorGetsPriorityBack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		act  func(g *engine.Game) error // player 0 acts with priority in their precombat main phase, holding the Island they drew
	}{
		{name: "tap_ancient_tomb_at_2_life", act: func(g *engine.Game) error {
			tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
			engine.SetLife(g, 0, 2)
			return g.TapForMana(0, tomb, engine.ManaChoice{})
		}},
		{name: "play_land_at_0_life", act: func(g *engine.Game) error {
			engine.SetLife(g, 0, 0)
			_, err := g.PlayLand(0, inHand(t, g, 0, "Island"))
			return err
		}},
		{name: "cast_spell_at_0_life", act: func(g *engine.Game) error {
			engine.SetLife(g, 0, 0)
			engine.PutInHand(g, 0, "Sol Ring")
			engine.AddMana(g, 0, model.ColorColorless)
			return g.CastSpell(0, inHand(t, g, 0, "Sol Ring"), engine.CastChoices{})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)

			if err := tc.act(g); err != nil {
				t.Fatalf("player 0's action returned unexpected error: %v", err)
			}

			if !g.HasLost(0) {
				t.Errorf("HasLost(0) right after acting = false, want true")
			}
			if got, ok := engine.PriorityPlayer(g); !ok || got != 1 {
				t.Errorf("PriorityPlayer() after player 0 lost = %d, %t, want 1, true", got, ok)
			}
		})
	}
}
