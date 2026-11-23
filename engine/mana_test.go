package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestRule305_6_BasicLandTapsForItsColor checks 305.6, 605.3b: a basic land has "{T}: Add [its mana symbol]"; activating it taps the land
// and adds the mana right away, without using the stack.
func TestRule305_6_BasicLandTapsForItsColor(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	island := mustPlayIsland(t, g)

	if err := g.TapForMana(0, island); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	if !g.IsTapped(island) {
		t.Errorf("IsTapped(Island) = false, want true")
	}
	if got := g.ManaInPool(0, engine.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", engine.ColorBlue, got)
	}
	if got := g.PriorityPlayer(); got != 0 {
		t.Errorf("PriorityPlayer() = %d, want 0: a mana ability doesn't pass priority", got)
	}
}

// TestRule107_5_TappedLandCantTapAgain checks 107.5, 118.3: a permanent that's already tapped can't be tapped again to pay a {T} cost.
func TestRule107_5_TappedLandCantTapAgain(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	if err := g.TapForMana(0, island); !errors.Is(err, engine.ErrTapped) {
		t.Errorf("second TapForMana(0, Island) error = %v, want %v", err, engine.ErrTapped)
	}
	if got := g.ManaInPool(0, engine.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", engine.ColorBlue, got)
	}
}

// TestRule500_5_ManaPoolEmptiesAtEndOfStep checks 106.4, 500.5: unspent mana empties from every mana pool as a step or phase ends.
func TestRule500_5_ManaPoolEmptiesAtEndOfStep(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	passAll(g) // the precombat main phase ends

	if got := g.ManaInPool(0, engine.ColorBlue); got != 0 {
		t.Errorf("ManaInPool(0, %v) after the main phase ended = %d, want 0", engine.ColorBlue, got)
	}
}

// TestRule502_3_ActivePlayerUntapsTheirPermanents checks 502.3: in their untap step the active player untaps their permanents, and only theirs.
func TestRule502_3_ActivePlayerUntapsTheirPermanents(t *testing.T) {
	t.Parallel()

	g := newGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	for g.ActivePlayer() == 0 {
		passAll(g)
	}
	if !g.IsTapped(island) {
		t.Fatalf("IsTapped(Island) on player 1's turn = false, want true: player 1's untap step doesn't untap player 0's permanents")
	}

	for g.ActivePlayer() != 0 {
		passAll(g)
	}
	if g.IsTapped(island) {
		t.Errorf("IsTapped(Island) on player 0's next turn = true, want false")
	}
}
