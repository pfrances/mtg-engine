package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGingerCreatesAGingerbruteAtEachUpkeepWhileYoureTheMonarch checks its first and last abilities, at another player's upkeep.
func TestGingerCreatesAGingerbruteAtEachUpkeepWhileYoureTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Ginger, Queen of Sweets"}, permanentsNamed(
		"Forest", "Forest", "Forest", "Forest", "Forest", "Forest")...))
	mustCastAndResolve(t, g, "Ginger, Queen of Sweets")
	wantMonarch(t, g, 0)
	mustPassTo(t, g, 4, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Gingerbrute"); got != 1 {
		t.Errorf("there are %d Gingerbrute tokens, want 1", got)
	}
}

// TestGingerCreatesNothingWhileYoureNotTheMonarch checks "if you're the monarch" (603.4).
func TestGingerCreatesNothingWhileYoureNotTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Ginger, Queen of Sweets")...))
	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want nothing to have triggered", names(g, got))
	}
}

// TestGingerIsSacrificedForSixLife checks "{2}, {T}, Sacrifice Ginger: You gain 6 life.".
func TestGingerIsSacrificedForSixLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Ginger, Queen of Sweets", "Forest", "Forest")...))
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Ginger, Queen of Sweets").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Ginger) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 26 {
		t.Errorf("Player(0).Life = %d, want 26", got)
	}
}
