package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule608_3a_PermanentSpellResolvesOntoTheBattlefield checks 117.4, 608.1, 608.3a: when all players pass in succession, the spell on top of the stack resolves instead of the step ending,
// and a permanent spell with no target becomes a permanent on the battlefield under its controller's control.
func TestRule608_3a_PermanentSpellResolvesOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithFloatingMana(t, g, 0, "Sol Ring", engine.ColorColorless)

	passAll(g)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want empty", got)
	}
	if got, want := permanentNames(g, 0), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %v, want %v", got, want)
	}
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() = %v, want %v: the spell resolved instead", got, engine.StepPrecombatMain)
	}
}

// TestRule117_3b_ActivePlayerReceivesPriorityAfterResolution checks 117.3b: after a spell resolves, the active player receives priority, whoever cast it.
func TestRule117_3b_ActivePlayerReceivesPriorityAfterResolution(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	g.PassPriority() // player 0
	g.PassPriority() // player 1
	mustCastWithFloatingMana(t, g, 2, "Opt", engine.ColorBlue)

	passAll(g) // players 2, 3, 0 and 1

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want empty", got)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 0 {
		t.Errorf("PriorityPlayer() after Opt resolved = %d, %t, want 0, true", got, ok)
	}
}

// TestRule405_5_LastInFirstOut checks 405.2, 405.5: when all players pass in succession, the last object put on the stack resolves first.
func TestRule405_5_LastInFirstOut(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithFloatingMana(t, g, 0, "Sol Ring", engine.ColorColorless)
	mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)

	passAll(g)

	if got, want := g.Stack(), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Stack() after one resolution = %v, want %v", got, want)
	}
	if got := permanentNames(g, 0); slices.Contains(got, "Sol Ring") {
		t.Errorf("Permanents(0) names = %v, want no Sol Ring: it hasn't resolved yet", got)
	}
}

// TestRule608_2n_InstantsAndSorceriesGoToTheGraveyard checks 608.2n, 404.1: as the final part of its resolution, an instant or sorcery spell is put into its owner's graveyard.
func TestRule608_2n_InstantsAndSorceriesGoToTheGraveyard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
	}{
		{name: "instant", card: "Opt"},
		{name: "sorcery", card: "Ponder"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			mustCastWithFloatingMana(t, g, 0, tc.card, engine.ColorBlue)

			passAll(g)

			if got, want := g.Graveyard(0), []string{tc.card}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %v, want %v", got, want)
			}
			if got := g.Permanents(0); len(got) != 0 {
				t.Errorf("Permanents(0) = %+v, want empty", got)
			}
		})
	}
}

// TestRule500_5_ManaStaysInThePoolThroughAResolution checks 500.5, 117.4, 106.4: mana empties from the pools only as a step ends,
// and a spell resolving doesn't end the step.
func TestRule500_5_ManaStaysInThePoolThroughAResolution(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.AddMana(g, 0, engine.ColorGreen)
	mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)

	passAll(g) // Opt resolves

	if got, want := g.Graveyard(0), []string{"Opt"}; !slices.Equal(got, want) {
		t.Fatalf("Graveyard(0) = %v, want %v", got, want)
	}
	if got := g.ManaInPool(0, engine.ColorGreen); got != 1 {
		t.Errorf("ManaInPool(0, %v) after Opt resolved = %d, want 1", engine.ColorGreen, got)
	}
}

// TestRule117_4_PassesStartOverAfterAResolution checks 117.3b, 117.4: after an object resolves, the active player receives priority and the passes start over,
// so neither the next object resolves nor the step ends until every player still in the game passes again.
func TestRule117_4_PassesStartOverAfterAResolution(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithFloatingMana(t, g, 0, "Sol Ring", engine.ColorColorless)
	mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)
	passAll(g) // Opt resolves

	g.PassPriority() // player 0
	g.PassPriority() // player 1
	g.PassPriority() // player 2

	if got, want := g.Stack(), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Stack() after three of four passes = %v, want %v", got, want)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 3 {
		t.Errorf("PriorityPlayer() = %d, %t, want 3, true", got, ok)
	}

	g.PassPriority() // player 3: Sol Ring resolves

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() after four passes = %v, want empty", got)
	}
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() = %v, want %v: the stack wasn't empty, so the passes resolved Sol Ring instead", got, engine.StepPrecombatMain)
	}
}

// permanentNames returns the names of the permanents the player controls.
func permanentNames(g *engine.Game, p int) []string {
	var names []string
	for _, perm := range g.Permanents(p) {
		names = append(names, perm.Name)
	}
	return names
}
