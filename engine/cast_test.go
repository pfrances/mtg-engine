package engine_test

import (
	"errors"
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

// TestRule601_2h_CastingPaysTheManaCost checks 601.2h, 118.3a, 202.1a: the caster pays the spell's mana cost by removing that mana from their mana pool.
func TestRule601_2h_CastingPaysTheManaCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Opt")
	engine.AddMana(g, 0, engine.ColorBlue)
	engine.AddMana(g, 0, engine.ColorBlue)

	if err := g.CastSpell(0, "Opt"); err != nil {
		t.Fatalf("CastSpell(0, Opt) returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, engine.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) after paying {U} out of two blue = %d, want 1", engine.ColorBlue, got)
	}
}

// TestRule118_3_CantCastWithoutTheMana checks 118.3, 601.2h, 107.4a: a player can't pay a cost without the mana to pay it fully, and colored mana in a cost is paid only with mana of that color.
// The casting is then illegal and the game returns to the moment before it (601.2, 734): the card stays in hand and no mana is spent.
func TestRule118_3_CantCastWithoutTheMana(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		pool []engine.Color
	}{
		{name: "empty_pool", card: "Opt"},
		{name: "wrong_color", card: "Opt", pool: []engine.Color{engine.ColorGreen, engine.ColorGreen}},
		{name: "colored_mana_cant_pay_generic_twice", card: "Mana Leak", pool: []engine.Color{engine.ColorBlue}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, tc.card)
			for _, c := range tc.pool {
				engine.AddMana(g, 0, c)
			}

			if err := g.CastSpell(0, tc.card); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("CastSpell(0, %s) with %v in pool error = %v, want %v", tc.card, tc.pool, err, engine.ErrNotEnoughMana)
			}
			if got := g.Hand(0); !slices.Contains(got, tc.card) {
				t.Errorf("Hand(0) = %v, want it to hold %s", got, tc.card)
			}
			if got := g.Stack(); len(got) != 0 {
				t.Errorf("Stack() = %v, want empty", got)
			}
			for _, c := range allColors() {
				if got, want := g.ManaInPool(0, c), countOf(tc.pool, c); got != want {
					t.Errorf("ManaInPool(0, %v) = %d, want %d", c, got, want)
				}
			}
		})
	}
}

// TestRule107_4b_GenericManaIsPaidWithAnyType checks 107.4b, 202.1a: generic mana in a cost can be paid with any type of mana, once the colored symbols are matched.
func TestRule107_4b_GenericManaIsPaidWithAnyType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		pool []engine.Color
	}{
		{name: "colored_pays_generic", card: "Sol Ring", pool: []engine.Color{engine.ColorBlue}},
		{name: "colored_symbol_keeps_its_color", card: "Mana Leak", pool: []engine.Color{engine.ColorGreen, engine.ColorBlue}},
		{name: "colorless_pays_generic", card: "Mana Leak", pool: []engine.Color{engine.ColorBlue, engine.ColorColorless}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, tc.card)
			for _, c := range tc.pool {
				engine.AddMana(g, 0, c)
			}

			if err := g.CastSpell(0, tc.card); err != nil {
				t.Fatalf("CastSpell(0, %s) with %v in pool returned unexpected error: %v", tc.card, tc.pool, err)
			}
			for _, c := range allColors() {
				if got := g.ManaInPool(0, c); got != 0 {
					t.Errorf("ManaInPool(0, %v) = %d, want 0", c, got)
				}
			}
		})
	}
}
