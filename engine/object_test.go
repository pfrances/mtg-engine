package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestUnknownObjectReadsAsZero checks that an ID no object has ever had, ID 0 included, reads as no object: the zero value of every getter, and no panic.
func TestUnknownObjectReadsAsZero(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t) // its first card is an Island

	for _, id := range []engine.ObjectID{0, -1, 9999} {
		if got := g.Name(id); got != "" {
			t.Errorf("Name(%d) = %q, want empty", id, got)
		}
		if got := g.Damage(id); got != 0 {
			t.Errorf("Damage(%d) = %d, want 0", id, got)
		}
		if got := g.Counters(id, engine.CounterKindMinusOneMinusOne); got != 0 {
			t.Errorf("Counters(%d, -1/-1) = %d, want 0", id, got)
		}
		if tapped, ok := g.IsTapped(id); tapped || ok {
			t.Errorf("IsTapped(%d) = %t, %t, want false, false", id, tapped, ok)
		}
	}
}

// TestUnknownPlayerReadsAsZero checks that a PlayerID no player has reads as no player: the zero value of every getter, and no panic.
func TestUnknownPlayerReadsAsZero(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)

	for _, p := range []engine.PlayerID{-1, 4} {
		if got := g.LibrarySize(p); got != 0 {
			t.Errorf("LibrarySize(%d) = %d, want 0", p, got)
		}
		if got := g.Hand(p); got != nil {
			t.Errorf("Hand(%d) = %v, want nil", p, got)
		}
		if got := g.Graveyard(p); got != nil {
			t.Errorf("Graveyard(%d) = %v, want nil", p, got)
		}
		if got := g.CommandZone(p); got != nil {
			t.Errorf("CommandZone(%d) = %v, want nil", p, got)
		}
		if got := g.Permanents(p); got != nil {
			t.Errorf("Permanents(%d) = %v, want nil", p, got)
		}
		if got := g.Commanders(p); got != nil {
			t.Errorf("Commanders(%d) = %v, want nil", p, got)
		}
		if got := g.Life(p); got != 0 {
			t.Errorf("Life(%d) = %d, want 0", p, got)
		}
		if got := g.HasLost(p); got {
			t.Errorf("HasLost(%d) = %t, want false", p, got)
		}
		if got := g.PoisonCounters(p); got != 0 {
			t.Errorf("PoisonCounters(%d) = %d, want 0", p, got)
		}
		if got := g.ManaInPool(p, engine.ColorBlue); got != 0 {
			t.Errorf("ManaInPool(%d, blue) = %d, want 0", p, got)
		}
		if got := g.CommanderDamage(p, 0); got != 0 {
			t.Errorf("CommanderDamage(%d, 0) = %d, want 0", p, got)
		}
	}
}
