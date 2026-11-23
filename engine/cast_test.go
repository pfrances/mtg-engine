package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule601_2a_CastingPutsTheCardOnTheStack checks 601.2a, 117.3c: casting a spell moves the card from the caster's hand to the top of the stack,
// and the caster receives priority afterward.
func TestRule601_2a_CastingPutsTheCardOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Sol Ring")
	mustTapForMana(t, g, 0, mustPlayIsland(t, g))

	if err := g.CastSpell(0, "Sol Ring"); err != nil {
		t.Fatalf("CastSpell(0, Sol Ring) returned unexpected error: %v", err)
	}

	if got, want := g.Stack(), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty", got)
	}
	if got := g.PriorityPlayer(); got != 0 {
		t.Errorf("PriorityPlayer() = %d, want 0", got)
	}
}

// TestRule117_4_CastingASpellRestartsThePasses checks 117.3c, 117.4: casting a spell is an action, so the passes made before it don't count toward all players passing in succession.
func TestRule117_4_CastingASpellRestartsThePasses(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 3, "Opt")
	engine.AddMana(g, 3, engine.ColorBlue) // floating, so player 3 takes no action before casting
	g.PassPriority()                       // player 0
	g.PassPriority()                       // player 1
	g.PassPriority()                       // player 2

	if err := g.CastSpell(3, "Opt"); err != nil {
		t.Fatalf("CastSpell(3, Opt) returned unexpected error: %v", err)
	}
	g.PassPriority() // player 3
	g.PassPriority() // player 0
	g.PassPriority() // player 1

	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() = %v, want %v", got, engine.StepPrecombatMain)
	}
	if got := g.PriorityPlayer(); got != 2 {
		t.Errorf("PriorityPlayer() = %d, want 2: player 2 hasn't passed since player 3 cast Opt", got)
	}
	if got, want := g.Stack(), []string{"Opt"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
}
