package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSkylineDespotCreatesADragonAtYourUpkeepWhileYoureTheMonarch checks its two triggered abilities, and that another player's upkeep creates nothing.
func TestSkylineDespotCreatesADragonAtYourUpkeepWhileYoureTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Skyline Despot"}, permanentsNamed(
		"Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...))
	mustCastAndResolve(t, g, "Skyline Despot")
	wantMonarch(t, g, 0)

	mustPassTo(t, g, 4, model.StepDraw)
	if got := permanentsCount(g, "Dragon Token"); got != 0 {
		t.Errorf("there are %d Dragon tokens after another player's upkeep, want 0", got)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Dragon Token"); got != 1 {
		t.Errorf("there are %d Dragon tokens after your upkeep, want 1", got)
	}
}

// TestSkylineDespotCreatesNothingWhileYoureNotTheMonarch checks "if you're the monarch" (603.4).
func TestSkylineDespotCreatesNothingWhileYoureNotTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Skyline Despot")...))
	mustPassTo(t, g, 5, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want nothing to have triggered", names(g, got))
	}
}
